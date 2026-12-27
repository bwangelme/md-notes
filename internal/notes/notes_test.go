package notes

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirstSave(t *testing.T) {
	r, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir, err := r.CreateDir("", "计划")
	if err != nil {
		t.Fatal(err)
	}
	const content = "# 今天\n- [ ] 阅读\n"
	file, err := r.CreateFile(dir, " 周一 ", content)
	if err != nil {
		t.Fatal(err)
	}
	if file.Path != "计划/周一.md" || file.Content != content || file.Version == "" {
		t.Fatalf("first save returned %+v", file)
	}
	if _, err := r.CreateFile(dir, "周一.md", "重复"); err == nil {
		t.Fatal("duplicate name accepted")
	}
	onDisk, err := r.Read(file.Path)
	if err != nil || onDisk != file {
		t.Fatalf("read after duplicate = %+v, %v", onDisk, err)
	}
	saved, err := r.Save(file.Path, "新版本", file.Version)
	if err != nil || saved.Conflict {
		t.Fatalf("second save = %+v, %v", saved, err)
	}
	stale, err := r.Save(file.Path, "旧版本", file.Version)
	if err != nil || !stale.Conflict {
		t.Fatalf("stale save = %+v, %v", stale, err)
	}
}

func TestDraftName(t *testing.T) {
	r, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "   ", ".hidden", "a/b", "CON"} {
		if _, err := r.CreateFile("", name, "内容"); err == nil {
			t.Fatalf("unexpectedly accepted %q", name)
		}
	}
	entries, err := os.ReadDir(r.Dir())
	if err != nil || len(entries) != 0 {
		t.Fatalf("unexpected files = %v, %v", entries, err)
	}
	for _, name := range []string{"空白.md", "text.txt", "doc.markdown"} {
		file, err := r.CreateFile("", name, "")
		if err != nil || file.Path != name {
			t.Fatalf("create %q = %+v, %v", name, file, err)
		}
		if info, err := os.Stat(filepath.Join(r.Dir(), name)); err != nil || info.Size() != 0 {
			t.Fatalf("empty file = %v, %v", info, err)
		}
	}
}
