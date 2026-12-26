package lint

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// ScanPackage scans the first lines to see which package it is
func ScanPackage(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		stmt := strings.TrimSpace(scanner.Text())
		if IsEmptyOrComment(stmt) {
			continue
		}

		if !strings.HasPrefix(stmt, "package ") {
			return "", fmt.Errorf("reader does not start with \"package\"")
		}

		pkg := strings.TrimPrefix(stmt, "package ")
		pkg = strings.TrimSuffix(pkg, ";")
		return pkg, nil
	}

	return "", fmt.Errorf("empty scanner")
}

// ScanImports gets all import statements from a Java file and stops reading after the
// import block.
func ScanImports(r io.Reader) []string {
	scanner := bufio.NewScanner(r)

	imports := make([]string, 0)
	for scanner.Scan() {
		statements := strings.Split(scanner.Text(), ";")
		nextOk := true // whether we left the import block
		for _, stmt := range statements {
			// check import block presence
			if !nextOk {
				continue
			}

			stmt = strings.TrimSpace(stmt)
			if IsEmptyOrComment(stmt) {
				continue
			}

			if !strings.HasPrefix(stmt, "import ") {
				nextOk = false
				continue
			}

			// actual reading
			item := strings.TrimPrefix(stmt, "import ")
			item = strings.TrimPrefix(item, "static ")
			imports = append(imports, item)
		}

		if !nextOk {
			break
		}
	}

	return imports
}
