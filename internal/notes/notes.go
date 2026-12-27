// Package notes reads and writes the documents below one root folder. Every
// path it takes or returns is relative to that root and uses forward slashes.
package notes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxFileSize = 10 << 20
	// maxEntries keeps a badly chosen root (a home folder, a disk) from
	// freezing the app.
	maxEntries = 20000
	trashDir   = ".trash"
)

// Node is a folder or document in the tree.
type Node struct {
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	IsDir    bool    `json:"isDir"`
	Children []*Node `json:"children"`
}

// Tree is the content of the root folder.
type Tree struct {
	Nodes []*Node `json:"nodes"`
	// Truncated is set when the folder holds more entries than are listed.
	Truncated bool `json:"truncated"`
}

// Document is a file's text plus a version identifying exactly that text.
type Document struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Version string `json:"version"`
}

// SaveResult reports a save. On Conflict nothing was written, because the file
// no longer has the version the edit was based on.
type SaveResult struct {
	Version  string `json:"version"`
	Conflict bool   `json:"conflict"`
}

// Root is the documents folder.
type Root struct{ dir string }

// Open returns the root at dir, which must be an existing folder.
func Open(dir string) (*Root, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("请填写完整的绝对路径")
	}
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("目录不存在：%s", dir)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("不是目录：%s", dir)
	}
	return &Root{dir: filepath.Clean(dir)}, nil
}

// Dir is the absolute path of the root.
func (r *Root) Dir() string { return r.dir }

// Abs turns a relative path into an absolute one, refusing any that leaves the
// root. The root itself is "".
func (r *Root) Abs(rel string) (string, error) {
	if rel == "" {
		return r.dir, nil
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("路径不在笔记目录内：%s", rel)
	}
	return filepath.Join(r.dir, local), nil
}

func (r *Root) absItem(rel string) (string, error) {
	if path.Clean(rel) == "." {
		return "", errors.New("不能对笔记根目录执行此操作")
	}
	return r.Abs(rel)
}

// Tree lists all folders and documents. Hidden entries, node_modules and other
// file types are left out; so are folders that cannot be read.
func (r *Root) Tree() (Tree, error) {
	left := maxEntries
	nodes, err := r.list("", &left)
	if err != nil {
		return Tree{}, fmt.Errorf("读取笔记目录失败：%w", err)
	}
	return Tree{Nodes: nodes, Truncated: left <= 0}, nil
}

func (r *Root) list(rel string, left *int) ([]*Node, error) {
	entries, err := os.ReadDir(filepath.Join(r.dir, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	nodes := []*Node{}
	for _, e := range entries {
		if *left <= 0 {
			break
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") || name == "node_modules" {
			continue
		}
		if !e.IsDir() && !isDocument(name) {
			continue
		}
		*left--
		n := &Node{Name: name, Path: path.Join(rel, name), IsDir: e.IsDir(), Children: []*Node{}}
		if n.IsDir {
			if children, err := r.list(n.Path, left); err == nil {
				n.Children = children
			}
		}
		nodes = append(nodes, n)
	}
	slices.SortStableFunc(nodes, func(a, b *Node) int {
		if a.IsDir != b.IsDir {
			if a.IsDir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return nodes, nil
}

func isDocument(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".txt":
		return true
	}
	return false
}

// Read loads a document.
func (r *Root) Read(rel string) (Document, error) {
	p, err := r.absItem(rel)
	if err != nil {
		return Document{}, err
	}
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Document{}, fmt.Errorf("文件不存在：%s", rel)
	}
	if err != nil {
		return Document{}, err
	}
	if info.Size() > maxFileSize {
		return Document{}, fmt.Errorf("文件超过 10 MB，无法打开：%s", rel)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return Document{}, err
	}
	// Saving text that was decoded lossily would destroy the original.
	if !utf8.Valid(data) {
		return Document{}, fmt.Errorf("文件不是 UTF-8 编码，无法打开：%s", rel)
	}
	return Document{Path: rel, Content: string(data), Version: version(data)}, nil
}

// Save writes content if the file still has the version base. An empty base
// writes unconditionally.
func (r *Root) Save(rel, content, base string) (SaveResult, error) {
	p, err := r.absItem(rel)
	if err != nil {
		return SaveResult{}, err
	}
	// Replace the file a symlink points to, not the link.
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(p); err == nil {
		mode = info.Mode().Perm()
	}
	if base != "" {
		data, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			return SaveResult{Conflict: true}, nil
		}
		if err != nil {
			return SaveResult{}, err
		}
		if version(data) != base {
			return SaveResult{Conflict: true}, nil
		}
	}
	data := []byte(content)
	if err := writeAtomic(p, data, mode); err != nil {
		return SaveResult{}, fmt.Errorf("保存失败：%w", err)
	}
	return SaveResult{Version: version(data)}, nil
}

// writeAtomic makes sure a crash leaves either the old or the new content.
func writeAtomic(p string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".md-notes-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails harmlessly after the rename
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(f.Name(), mode)
	}
	if err == nil {
		err = os.Rename(f.Name(), p)
	}
	return err
}

// CreateFile writes the first version of a draft. Exclusive creation keeps a
// duplicate name from ever turning into an overwrite.
func (r *Root) CreateFile(dir, name, content string) (Document, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Document{}, errors.New("名称不能为空")
	}
	if !isDocument(name) {
		name += ".md"
	}
	rel, p, err := r.newItem(dir, name)
	if err != nil {
		return Document{}, err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return Document{}, fmt.Errorf("已存在同名文件：%s", name)
	}
	if err != nil {
		return Document{}, err
	}
	if _, err = f.WriteString(content); err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return Document{}, fmt.Errorf("创建文档失败：%w", errors.Join(err, os.Remove(p)))
	}
	return Document{Path: rel, Content: content, Version: version([]byte(content))}, nil
}

// CreateDir makes a folder in dir and returns its path.
func (r *Root) CreateDir(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	rel, p, err := r.newItem(dir, name)
	if err != nil {
		return "", err
	}
	err = os.Mkdir(p, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("已存在同名目录：%s", name)
	}
	return rel, err
}

// Rename gives an item a new name in the same folder and returns its new path.
func (r *Root) Rename(rel, name string) (string, error) {
	from, err := r.absItem(rel)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(from)
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if !info.IsDir() && !isDocument(name) {
		name += filepath.Ext(rel)
	}
	parent := path.Dir(rel)
	if parent == "." {
		parent = ""
	}
	next, to, err := r.newItem(parent, name)
	if err != nil {
		return "", err
	}
	// On a case-insensitive disk "a.md" -> "A.md" finds the file itself.
	if other, err := os.Stat(to); err == nil && !os.SameFile(info, other) {
		return "", fmt.Errorf("已存在同名项目：%s", name)
	}
	return next, os.Rename(from, to)
}

// Trash moves an item into the hidden .trash folder of the root, from where it
// can be recovered by hand.
func (r *Root) Trash(rel string) error {
	from, err := r.absItem(rel)
	if err != nil {
		return err
	}
	bin := filepath.Join(r.dir, trashDir)
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	to := filepath.Join(bin, time.Now().Format("20060102-150405.000")+" "+filepath.Base(from))
	if err := os.Rename(from, to); err != nil {
		return fmt.Errorf("删除失败：%w", err)
	}
	return nil
}

func (r *Root) newItem(dir, name string) (rel, abs string, err error) {
	if err := checkName(name); err != nil {
		return "", "", err
	}
	rel = path.Join(dir, name)
	abs, err = r.absItem(rel)
	return rel, abs, err
}

// checkName applies the Windows rules everywhere, so that a notes folder can be
// synced between machines.
func checkName(name string) error {
	switch {
	case name == "":
		return errors.New("名称不能为空")
	case strings.HasPrefix(name, "."):
		return errors.New("名称不能以 . 开头")
	case strings.HasSuffix(name, "."):
		return errors.New("名称不能以 . 结尾")
	case len(name) > 240:
		return errors.New("名称过长")
	case strings.ContainsAny(name, `\/:*?"<>|`) || strings.ContainsFunc(name, func(c rune) bool { return c < ' ' }):
		return errors.New(`名称不能包含 \ / : * ? " < > |`)
	}
	stem, _, _ := strings.Cut(strings.ToUpper(name), ".")
	reserved := stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" ||
		len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9'
	if reserved {
		return fmt.Errorf("%s 是系统保留名称", name)
	}
	return nil
}

func version(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
