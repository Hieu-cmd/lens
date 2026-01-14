package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ResolveXDGPicturesDir returns the XDG pictures directory
func ResolveXDGPicturesDir() string {
	// 1. Check XDG_PICTURES_DIR env
	if dir := os.Getenv("XDG_PICTURES_DIR"); dir != "" {
		return expandHome(dir)
	}

	// 2. Try xdg-user-dir command
	out, err := exec.Command("xdg-user-dir", "PICTURES").Output()
	if err == nil {
		dir := strings.TrimSpace(string(out))
		if dir != "" && dir != os.Getenv("HOME") {
			return dir
		}
	}

	// 3. Fallback to ~/Pictures
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Pictures")
}

// DefaultOutputDir returns the default output directory for Lens
func DefaultOutputDir() string {
	return filepath.Join(ResolveXDGPicturesDir(), "Lens")
}

// DefaultVideosDir returns the default directory for recordings
func DefaultVideosDir() string {
	// Check XDG_VIDEOS_DIR first
	if dir := os.Getenv("XDG_VIDEOS_DIR"); dir != "" {
		return filepath.Join(expandHome(dir), "Lens")
	}

	// Try xdg-user-dir command
	out, err := exec.Command("xdg-user-dir", "VIDEOS").Output()
	if err == nil {
		dir := strings.TrimSpace(string(out))
		if dir != "" && dir != os.Getenv("HOME") {
			return filepath.Join(dir, "Lens")
		}
	}

	// Fallback to ~/Videos/Lens
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Videos", "Lens")
}

// ExpandPattern expands pattern tokens with timestamp values
func ExpandPattern(pattern string, t time.Time) string {
	replacer := strings.NewReplacer(
		"%y", t.Format("2006"),
		"%mo", t.Format("01"),
		"%d", t.Format("02"),
		"%h", t.Format("15"),
		"%mi", t.Format("04"),
		"%s", t.Format("05"),
	)
	return replacer.Replace(pattern)
}

// GenerateOutputPath generates a full output path from pattern
func GenerateOutputPath(baseDir, pattern, format string, t time.Time) (string, error) {
	expanded := ExpandPattern(pattern, t)
	fullPath := filepath.Join(baseDir, expanded+"."+format)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	return fullPath, nil
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
