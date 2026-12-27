package notes

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// EnsureWikiPage opens a fixed wiki location, creating only missing files.
func (r *Root) EnsureWikiPage(page string) (string, error) {
	var dir, name string
	switch page {
	case "today":
		dir, name = "diary", time.Now().Format(time.DateOnly)+".md"
	case "index":
		name = "index.md"
	case "diary":
		dir, name = "diary", "diary.md"
	default:
		return "", errors.New("未知的笔记页面")
	}

	if dir != "" {
		if _, err := r.diaryDir(true); err != nil {
			return "", err
		}
	}
	rel, p, err := r.newItem(dir, name)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) {
		file, err := r.CreateFile(dir, name, "")
		if err != nil {
			return "", err
		}
		return file.Path, nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("不是普通文档：%s", rel)
	}
	return rel, nil
}

func (r *Root) diaryDir(create bool) (string, error) {
	dir := filepath.Join(r.dir, "diary")
	if create {
		if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("创建日记目录失败：%w", err)
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("笔记目录下的 diary 不是普通目录")
	}
	return dir, nil
}

// DiaryIndex renders only dated, nonblank entries. The editor applies the
// resulting text in one undoable change, using its normal versioned save.
func (r *Root) DiaryIndex() (string, error) {
	dir, err := r.diaryDir(false)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("读取日记目录失败：%w", err)
	}

	var out strings.Builder
	var year, month string
	// ReadDir sorts by name. Fixed-width ISO dates sort chronologically.
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		date, ok := strings.CutSuffix(entry.Name(), ".md")
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		day, err := time.Parse(time.DateOnly, date)
		if err != nil || day.Year() == 0 {
			continue
		}
		hasText, err := diaryHasText(filepath.Join(dir, entry.Name()))
		if err != nil {
			return "", fmt.Errorf("读取日记 %s 失败：%w", entry.Name(), err)
		}
		if !hasText {
			continue
		}
		if out.Len() == 0 {
			out.WriteString("# Diary\n")
		}
		if y := day.Format("2006"); year != y {
			year, month = y, ""
			fmt.Fprintf(&out, "\n## %s\n", year)
		}
		if m := day.Month().String(); month != m {
			month = m
			fmt.Fprintf(&out, "\n### %s\n\n", month)
		}
		fmt.Fprintf(&out, "- [%s](%s)\n", date, date)
	}
	return out.String(), nil
}

// Stop at the first non-whitespace character, even for large diaries.
func diaryHasText(filename string) (bool, error) {
	f, err := os.Open(filename)
	if err != nil {
		return false, err
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	for {
		ch, _, err := reader.ReadRune()
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if ch != '\uFEFF' && !unicode.IsSpace(ch) {
			return true, nil
		}
	}
}
