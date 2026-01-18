package scummatlas

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed static
var StaticFiles embed.FS

// CopyStaticFiles extracts embedded static files to the target directory
func CopyStaticFiles(outputdir string) error {
	targetDir := filepath.Join(outputdir, "static")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	return fs.WalkDir(StaticFiles, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip the root "static" directory itself
		if path == "static" {
			return nil
		}

		// Calculate relative path from "static/"
		relPath, err := filepath.Rel("static", path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(outputdir, "static", relPath)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		// Read file from embedded FS
		data, err := StaticFiles.ReadFile(path)
		if err != nil {
			return err
		}

		// Write to target location
		return os.WriteFile(targetPath, data, 0644)
	})
}
