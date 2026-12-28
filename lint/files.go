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

	"github.com/flatmod/flatmod/modfile"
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
	parser := NewJavaParser(reader)

	for parser.Advance() {
	}

	if parser.Err != nil {
		return file, fmt.Errorf("making file: %s: %w", path, parser.Err)
	}

	// only package imports
	file.Package = parser.Package

	takenNames := make([]string, 0)
	for _, imp := range parser.Imports {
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
		if strings.HasPrefix(path, ".") {
			return nil
		}

		// skip files in ignored paths
		for _, ignored := range file.IgnoredPaths {
			ignored = filepath.Clean(filepath.FromSlash(ignored))

			if path == ignored || strings.HasPrefix(path, ignored+string(filepath.Separator)) {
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

// GetPackagesFromFiles formats all package accesses from an array of files into a map
func GetPackagesFromFiles(files []File) map[string][]string {
	packageAccess := make(map[string][]string)
	for _, file := range files {
		if _, ok := packageAccess[file.Package]; !ok {
			packageAccess[file.Package] = make([]string, 0)
		}

		for _, access := range file.Access {
			if slices.Contains(packageAccess[file.Package], access.Name) {
				continue
			}

			packageAccess[file.Package] = append(packageAccess[file.Package], access.Name)
		}
	}

	return packageAccess
}
