// Package settings persists the user's preferences as one JSON file.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Settings is everything the app remembers between runs.
type Settings struct {
	// NotesDir is the absolute path of the folder holding the documents. Empty
	// until the user picks one.
	NotesDir string `json:"notesDir"`
	Prefs    Prefs  `json:"prefs"`
}

// Prefs are owned by the frontend; the backend only stores them.
type Prefs struct {
	Theme        string   `json:"theme"`    // system | light | dark
	ViewMode     string   `json:"viewMode"` // edit | split | preview
	SidebarWidth int      `json:"sidebarWidth"`
	SideTab      string   `json:"sideTab"` // files | outline
	EditorRatio  float64  `json:"editorRatio"`
	Recent       []string `json:"recent"`   // most recently opened first
	Expanded     []string `json:"expanded"` // expanded folders in the tree
}

func defaults() Settings {
	return Settings{Prefs: Prefs{
		Theme: "system", ViewMode: "split",
		SidebarWidth: 270, SideTab: "files", EditorRatio: 0.5,
		Recent: []string{}, Expanded: []string{},
	}}
}

// Store guards the settings and the file behind them.
type Store struct {
	path string
	mu   sync.Mutex
	cur  Settings
}

// Open loads the settings in dir. A damaged file is set aside as .bad so that
// it neither blocks startup nor gets silently overwritten.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create settings dir: %w", err)
	}
	s := &Store{path: filepath.Join(dir, "settings.json"), cur: defaults()}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	if err := json.Unmarshal(data, &s.cur); err != nil {
		s.cur = defaults()
		if err := os.Rename(s.path, s.path+".bad"); err != nil {
			return nil, fmt.Errorf("set aside damaged settings: %w", err)
		}
	}
	return s, nil
}

// Get returns the current settings.
func (s *Store) Get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

// SetNotesDir changes the documents folder. What was remembered about the old
// folder's files does not apply to the new one.
func (s *Store) SetNotesDir(dir string) error {
	return s.update(func(c *Settings) {
		if c.NotesDir != dir {
			c.Prefs.Recent, c.Prefs.Expanded = []string{}, []string{}
		}
		c.NotesDir = dir
	})
}

// SetPrefs replaces the preferences.
func (s *Store) SetPrefs(p Prefs) error {
	return s.update(func(c *Settings) { c.Prefs = p })
}

func (s *Store) update(change func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.cur
	change(&next)
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	s.cur = next
	return nil
}
