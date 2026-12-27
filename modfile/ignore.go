package modfile

import (
	"fmt"
	"path/filepath"
)

func applyIgnoreInstruction(file *File, body string) error {
	if body == "" {
		return fmt.Errorf("cannot ignore empty path")
	}

	path := filepath.Clean(body)
	if !filepath.IsLocal(path) {
		return fmt.Errorf("ignore path tries to access something outside the project's scope")
	}

	file.IgnoredPaths = append(file.IgnoredPaths, path)

	return nil
}
