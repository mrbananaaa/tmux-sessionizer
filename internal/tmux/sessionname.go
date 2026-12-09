package tmux

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// SanitizeSessionName take directory fullpath and get the base name
// then sanitize it from ., or - (whitespace), for example:
// /home/username/project/golang/sumadih wow -> sumadih-wow
func SanitizeSessionName(dir string) string {
	base := filepath.Base(dir)
	replacer := strings.NewReplacer(
		".", "-",
		" ", "-",
		"$", "x",
	)

	return replacer.Replace(base)
}

// ResolveSessionName returns a unique session name for the selected path.
// If a session with the base name already exists for this exact directory, it reuses it.
// If it belongs to a different directory, it appends the parent directory name (or a counter).
func ResolveSessionName(selectedPath string) string {
	base := SanitizeSessionName(selectedPath)
	candidate := base

	if HasSession(candidate) {
		if SessionPath(candidate) == selectedPath {
			return candidate // Same directory, reuse existing session
		}
		// Collision with a different path: try "parent_base"
		parent := filepath.Base(filepath.Dir(selectedPath))
		candidate = SanitizeSessionName(parent + "_" + base)
	}

	// Fallback counter if "parent_base" is also taken by another path
	counter := 2
	orig := candidate
	for HasSession(candidate) && SessionPath(candidate) != selectedPath {
		candidate = fmt.Sprintf("%s_%d", orig, counter)
		counter++
	}

	return candidate
}

// SessionPath returns the starting directory (#{session_path}) of an existing session.
func SessionPath(sessionName string) string {
	out, err := exec.Command(tmuxPath, "display-message", "-p", "-t", "="+sessionName, "#{session_path}").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
