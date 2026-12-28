package notes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// indexName is the document a link to a folder opens.
const indexName = "README.md"

// oldIndexes are the names the index pages had before README.md. Links written
// back then still lead to the renamed page.
var oldIndexes = map[string]string{
	"index.md":       indexName,
	"diary/diary.md": "diary/" + indexName,
}

// LinkTarget is the document a link leads to.
type LinkTarget struct {
	Path    string `json:"path"`
	Created bool   `json:"created"`
}

// LinkTarget finds the document for a link target relative to the root. A
// folder, or a target ending in "/", means its README.md. Like in VimWiki the
// .md extension may be left out. With create, a missing document is made along
// with its folders.
func (r *Root) LinkTarget(target string, create bool) (LinkTarget, error) {
	isDir := target == "" || strings.HasSuffix(target, "/")
	rel := strings.Trim(target, "/")
	if !isDir && !isDocument(rel) {
		info, err := r.stat(rel)
		if err != nil {
			return LinkTarget{}, err
		}
		page, err := r.stat(rel + ".md")
		if err != nil {
			return LinkTarget{}, err
		}
		switch {
		case page != nil && page.Mode().IsRegular():
			rel += ".md"
		case info != nil && info.IsDir():
			isDir = true
		case info != nil || looksLikeFile(rel):
			return LinkTarget{}, fmt.Errorf("不是笔记文档，无法打开：%s", rel)
		default:
			rel += ".md"
		}
	}
	if isDir {
		rel = path.Join(rel, indexName)
	}

	info, err := r.stat(rel)
	if err != nil {
		return LinkTarget{}, err
	}
	if info == nil {
		if renamed, ok := oldIndexes[rel]; ok {
			if info, err = r.stat(renamed); err != nil {
				return LinkTarget{}, err
			}
			if info != nil {
				rel = renamed
			}
		}
	}
	if info != nil {
		if !info.Mode().IsRegular() {
			return LinkTarget{}, fmt.Errorf("不是普通文档：%s", rel)
		}
		return LinkTarget{Path: rel}, nil
	}
	if !create {
		return LinkTarget{}, fmt.Errorf("文件不存在：%s", rel)
	}

	segments := strings.Split(rel, "/")
	last := len(segments) - 1
	// Check every name first, so that a bad one leaves no folders behind.
	for i, name := range segments {
		info, err := r.stat(path.Join(segments[:i+1]...))
		if err != nil {
			return LinkTarget{}, err
		}
		if info == nil {
			if err := checkName(name); err != nil {
				return LinkTarget{}, err
			}
		} else if !info.IsDir() {
			return LinkTarget{}, fmt.Errorf("不是目录：%s", path.Join(segments[:i+1]...))
		}
	}
	dir := path.Join(segments[:last]...)
	p, err := r.Abs(dir)
	if err != nil {
		return LinkTarget{}, err
	}
	if err := os.MkdirAll(p, 0o755); err != nil {
		return LinkTarget{}, fmt.Errorf("创建目录失败：%w", err)
	}
	file, err := r.CreateFile(dir, segments[last], "")
	if err != nil {
		return LinkTarget{}, err
	}
	return LinkTarget{Path: file.Path, Created: true}, nil
}

// stat returns nil without an error when nothing exists at rel.
func (r *Root) stat(rel string) (fs.FileInfo, error) {
	p, err := r.absItem(rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return info, err
}

// looksLikeFile tells "main.go" or "main.go:13" from a title such as "v1.2 计划".
func looksLikeFile(rel string) bool {
	ext, _, _ := strings.Cut(strings.TrimPrefix(filepath.Ext(rel), "."), ":")
	if ext == "" || ext[0] >= '0' && ext[0] <= '9' {
		return false
	}
	return !strings.ContainsFunc(ext, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9')
	})
}
