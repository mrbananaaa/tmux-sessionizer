package dir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Directory struct {
	Path      string `mapstructure:"path"`
	Recursive bool   `mapstructure:"recursive"`
}

func GetDirectories(searchPaths []Directory) ([]string, error) {
	var dirs []string

	for _, dir := range searchPaths {
		expandedPath, err := expandPath(dir.Path)
		if err != nil {
			return nil, fmt.Errorf("GetDirectories - failed expanding path %q: %w", dir.Path, err)
		}

		if dir.Recursive {
			childDirs, err := getChildDirs(expandedPath)
			if err != nil {
				return nil, fmt.Errorf("GetDirectories - couldn't get child dirs: %w", err)
			}

			dirs = append(dirs, childDirs...)

			for _, path := range childDirs {
				entries, err := getChildDirs(path)
				if err != nil {
					if errors.Is(err, fs.ErrPermission) {
						continue
					}
					return nil, fmt.Errorf("GetDirectories - couldn't get entries of the child dirs: %s, err: %w", path, err)
				}
				dirs = append(dirs, entries...)
			}
		} else {
			entries, err := getChildDirs(expandedPath)
			if err != nil {
				return nil, fmt.Errorf("GetDirectories - couldn't get entries of the child dirs: %s, err: %w", expandedPath, err)
			}
			dirs = append(dirs, entries...)
		}
	}

	return dirs, nil
}

// getChildDirs gets all of the directories inside an already-expanded path.
func getChildDirs(expandedPath string) ([]string, error) {
	var dirs []string

	entries, err := os.ReadDir(expandedPath)
	if err != nil {
		return nil, fmt.Errorf("getChildDirs - err read dir: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() || shouldSkipDir(entry.Name()) {
			continue
		}

		fullPath := filepath.Join(expandedPath, entry.Name())
		dirs = append(dirs, fullPath)
	}

	return dirs, nil
}

func shouldSkipDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}

	switch name {
	case "node_modules", "pnpm-store", "vendor", "__pycache__", "dist", "build", "target":
		return true
	}

	return false
}

// expandPath transforms paths with environment variables (e.g., "$HOME/project")
// or leading tilde (e.g., "~/project") into an expanded path.
func expandPath(path string) (string, error) {
	path = os.ExpandEnv(path)

	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expandPath - failed getting user home dir: %w", err)
		}
		return home, nil
	}

	if after, ok := strings.CutPrefix(path, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expandPath - failed getting user home dir: %w", err)
		}
		return filepath.Join(home, after), nil
	}

	return path, nil
}
