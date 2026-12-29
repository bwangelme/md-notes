package main

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"md-notes/internal/notes"
	"md-notes/internal/settings"
)

// fileURLPrefix is where the preview loads the notes folder's images from.
const fileURLPrefix = "/_notes/"

// NotesService is the API the frontend uses for documents and settings.
type NotesService struct {
	store *settings.Store
	quit  *quitGuard

	mu   sync.RWMutex
	root *notes.Root // nil until a usable folder is configured
}

func newNotesService(store *settings.Store, quit *quitGuard) *NotesService {
	s := &NotesService{store: store, quit: quit}
	// The folder may be gone, or on an unplugged disk: the app then starts
	// without one and asks again.
	if root, err := notes.Open(store.Get().NotesDir); err == nil {
		s.root = root
	}
	return s
}

// State is what the frontend needs to start.
type State struct {
	Settings settings.Settings `json:"settings"`
	// Ready is false when no usable notes folder is configured.
	Ready bool `json:"ready"`
}

// GetState returns the settings and whether the notes folder is usable.
func (s *NotesService) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return State{Settings: s.store.Get(), Ready: s.root != nil}
}

// ChooseDir shows the system folder picker. It returns "" when cancelled.
func (s *NotesService) ChooseDir() (string, error) {
	dialog := application.Get().Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true).
		SetTitle("选择笔记目录")
	if dir := s.store.Get().NotesDir; dir != "" {
		dialog.SetDirectory(dir)
	}
	return dialog.PromptForSingleSelection()
}

// SetNotesDir switches to another notes folder.
func (s *NotesService) SetNotesDir(dir string) (State, error) {
	root, err := notes.Open(strings.TrimSpace(dir))
	if err != nil {
		return State{}, err
	}
	if err := s.store.SetNotesDir(root.Dir()); err != nil {
		return State{}, err
	}
	s.mu.Lock()
	s.root = root
	s.mu.Unlock()
	return s.GetState(), nil
}

// SavePrefs stores the frontend's preferences.
func (s *NotesService) SavePrefs(p settings.Prefs) error { return s.store.SetPrefs(p) }

// Tree lists the notes folder.
func (s *NotesService) Tree() (notes.Tree, error) {
	root, err := s.current()
	if err != nil {
		return notes.Tree{}, err
	}
	return root.Tree()
}

// Read loads a document.
func (s *NotesService) Read(path string) (notes.Document, error) {
	root, err := s.current()
	if err != nil {
		return notes.Document{}, err
	}
	return root.Read(path)
}

// EnsureWikiPage returns the relative path for today, index or diary.
func (s *NotesService) EnsureWikiPage(page string) (string, error) {
	root, err := s.current()
	if err != nil {
		return "", err
	}
	return root.EnsureWikiPage(page)
}

// LinkTarget returns the document a link leads to, optionally creating it.
func (s *NotesService) LinkTarget(target string, create bool) (notes.LinkTarget, error) {
	root, err := s.current()
	if err != nil {
		return notes.LinkTarget{}, err
	}
	return root.LinkTarget(target, create)
}

// DiaryIndex builds Markdown for the nonempty days in the diary folder.
func (s *NotesService) DiaryIndex() (string, error) {
	root, err := s.current()
	if err != nil {
		return "", err
	}
	return root.DiaryIndex()
}

// Save writes a document unless it changed on disk since version base.
func (s *NotesService) Save(path, content, base string) (notes.SaveResult, error) {
	root, err := s.current()
	if err != nil {
		return notes.SaveResult{}, err
	}
	return root.Save(path, content, base)
}

// SaveImage stores a pasted image and returns its path.
func (s *NotesService) SaveImage(data []byte) (string, error) {
	root, err := s.current()
	if err != nil {
		return "", err
	}
	return root.SaveImage(data)
}

// CreateFile saves a draft without overwriting an existing document.
func (s *NotesService) CreateFile(dir, name, content string) (notes.Document, error) {
	root, err := s.current()
	if err != nil {
		return notes.Document{}, err
	}
	return root.CreateFile(dir, name, content)
}

// CreateDir makes a folder and returns its path.
func (s *NotesService) CreateDir(dir, name string) (string, error) {
	root, err := s.current()
	if err != nil {
		return "", err
	}
	return root.CreateDir(dir, name)
}

// Rename renames an item in place and returns its new path.
func (s *NotesService) Rename(path, name string) (string, error) {
	root, err := s.current()
	if err != nil {
		return "", err
	}
	return root.Rename(path, name)
}

// Trash moves an item to the notes folder's .trash.
func (s *NotesService) Trash(path string) error {
	root, err := s.current()
	if err != nil {
		return err
	}
	return root.Trash(path)
}

// OpenURL opens a link from the preview in the system browser.
func (s *NotesService) OpenURL(url string) error {
	lower := strings.ToLower(url)
	for _, scheme := range []string{"http://", "https://", "mailto:"} {
		if strings.HasPrefix(lower, scheme) {
			return application.Get().Browser.OpenURL(url)
		}
	}
	return errors.New("不支持打开这种链接")
}

// SetDirty tells the backend whether the editor holds unsaved text.
func (s *NotesService) SetDirty(dirty bool) { s.quit.setDirty(dirty) }

// Quit exits even if there is unsaved text.
func (s *NotesService) Quit() { s.quit.now() }

func (s *NotesService) current() (*notes.Root, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.root == nil {
		return nil, errors.New("还没有设置笔记目录")
	}
	return s.root, nil
}

// serveFiles answers image requests below fileURLPrefix from the notes folder.
func (s *NotesService) serveFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rel, ok := strings.CutPrefix(req.URL.Path, fileURLPrefix)
		if !ok {
			next.ServeHTTP(w, req)
			return
		}
		root, err := s.current()
		if err != nil || !isImage(rel) {
			http.NotFound(w, req)
			return
		}
		p, err := root.Abs(rel)
		if err != nil {
			http.NotFound(w, req)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, req, p)
	})
}

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".avif", ".ico":
		return true
	}
	return false
}
