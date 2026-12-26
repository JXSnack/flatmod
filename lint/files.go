package lint

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/JXSnack/flatmod/modfile"
)

// File represents a minimal version of a Java source file
type File struct {
	Path    string
	Package string
	Access  []Package // Access is all packages the file imports
}

// NewFileFromReader makes a new File struct based on the content of a Java file.
func NewFileFromReader(path string, reader io.Reader) (File, error) {
	file := File{Path: path, Access: make([]Package, 0)}
	scanner := bufio.NewScanner(reader)

	// get package
	var err error
	file.Package, err = ScanPackage(scanner)
	if err != nil {
		return file, fmt.Errorf("making file %s: %w", path, err)
	}

	// make access and ignore double package imports
	takenNames := make([]string, 0)
	scannedImports, err := ScanImports(scanner)
	if err != nil {
		return file, fmt.Errorf("making file %s: %w", path, err)
	}
	for _, imp := range scannedImports {
		splitImp := strings.Split(imp, ".")

		// no duplicates
		name := strings.Join(splitImp[:len(splitImp)-1], ".")
		if slices.Contains(takenNames, name) {
			continue
		}
		takenNames = append(takenNames, name)

		// add package access
		file.Access = append(file.Access, Package{Name: name})
	}

	return file, nil
}

// FindFiles finds all files belonging to a project defined in a modfile. Restrictions set by
// the modfile, such as ignored files/directories, are respected and not read.
func FindFiles(file *modfile.File, wd string) ([]File, error) {
	if wd == "" {
		wd = "."
	}

	files := make([]File, 0)

	err := filepath.WalkDir(wd, func(path string, d fs.DirEntry, err error) error {
		// skip files in ignored paths
		for _, ignored := range file.IgnoredPaths {
			if strings.HasPrefix(path, filepath.FromSlash(ignored)) {
				return nil
			}
		}

		if d.IsDir() {
			return nil
		}

		if !strings.HasSuffix(path, ".java") {
			return nil
		}

		// read file
		openFile, err := os.Open(path)
		if err != nil {
			return err
		}

		scannedFile, err := NewFileFromReader(path, bufio.NewReader(openFile))
		if err != nil {
			return err
		}
		files = append(files, scannedFile)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
