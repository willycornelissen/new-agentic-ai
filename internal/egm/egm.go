// Package egm embeds and extracts the Google Elephant-Goldfish Model (EGM)
// runtime plugin bundle configured for Google Antigravity.
package egm

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:bundle
var bundleFS embed.FS

const bundleRoot = "bundle"

// Extract writes the embedded EGM runtime plugin files into destDir.
// It returns the number of files written.
func Extract(destDir string) (int, error) {
	if strings.TrimSpace(destDir) == "" {
		return 0, fmt.Errorf("destination directory must not be empty")
	}

	written := 0
	err := fs.WalkDir(bundleFS, bundleRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(bundleRoot, path)
		if err != nil {
			return err
		}

		target := destDir
		if rel != "." {
			target = filepath.Join(destDir, rel)
		}

		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		data, err := bundleFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read embedded file %s: %w", path, err)
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create parent directory for %s: %w", target, err)
		}

		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}

		written++
		return nil
	})
	if err != nil {
		return written, fmt.Errorf("extract EGM bundle: %w", err)
	}

	return written, nil
}
