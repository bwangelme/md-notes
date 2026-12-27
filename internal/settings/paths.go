package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

type Directories struct {
	Settings string
	WebView  string
}

// The MSI creates this app-specific folder beside the executable. An unpacked
// exe in Downloads or a read-only Program Files directory keeps its old paths.
func windowsDataDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate MD Notes executable: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), "md-notes-data"), nil
}

func DataDirs() (Directories, error) {
	dirs := Directories{Settings: os.Getenv("MD_NOTES_DATA_DIR")}
	if runtime.GOOS == "windows" {
		dir, err := windowsDataDir()
		if err != nil {
			return Directories{}, err
		}
		if exists, err := isDirectory(dir); err != nil {
			return Directories{}, err
		} else if exists {
			if dirs.Settings == "" {
				dirs.Settings = dir
			}
			dirs.WebView = filepath.Join(dir, "WebView2")
			return dirs, nil
		}
	}
	if dirs.Settings == "" || runtime.GOOS == "windows" {
		base, err := os.UserConfigDir()
		if err != nil {
			return Directories{}, err
		}
		if dirs.Settings == "" {
			dirs.Settings = filepath.Join(base, "md-notes")
		}
		if runtime.GOOS == "windows" {
			dirs.WebView = filepath.Join(base, "md-notes.exe")
		}
	}
	return dirs, nil
}

func isDirectory(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect data directory: %w", err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("expected a data directory at %s", path)
	}
	return true, nil
}

// InitWindowsData runs as the installing user. Publish the new directory in
// one rename so upgrades, repairs and failed copies never replace live data.
func InitWindowsData() error {
	dir, err := windowsDataDir()
	if err != nil {
		return err
	}
	if exists, err := isDirectory(dir); err != nil || exists {
		return err
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(dir), ".md-notes-migrate-")
	if err != nil {
		return fmt.Errorf("prepare data directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(stage); err != nil {
			log.Printf("clean up migration directory: %v", err)
		}
	}()

	data, err := os.ReadFile(filepath.Join(base, "md-notes", "settings.json"))
	if errors.Is(err, fs.ErrNotExist) {
		data, err = json.MarshalIndent(defaults(), "", "  ")
	}
	if err != nil {
		return fmt.Errorf("prepare settings: %w", err)
	}
	if err := os.WriteFile(filepath.Join(stage, "settings.json"), data, 0o600); err != nil {
		return fmt.Errorf("install settings: %w", err)
	}

	profile := filepath.Join(stage, "WebView2")
	legacy := filepath.Join(base, "md-notes.exe")
	if exists, err := isDirectory(legacy); err != nil {
		return err
	} else if exists {
		// A running older version may still have a database locked. Keep its
		// original profile intact and never use a partially copied database.
		if err := os.CopyFS(profile, os.DirFS(legacy)); err != nil {
			log.Printf("cannot copy old WebView2 profile, starting with an empty one: %v", err)
			if err := os.RemoveAll(profile); err != nil {
				return fmt.Errorf("discard incomplete WebView2 copy: %w", err)
			}
		}
	}
	if err := os.MkdirAll(profile, 0o700); err != nil {
		return fmt.Errorf("create WebView2 profile: %w", err)
	}
	if err := os.Rename(stage, dir); err != nil {
		return fmt.Errorf("install MD Notes data: %w", err)
	}
	return nil
}
