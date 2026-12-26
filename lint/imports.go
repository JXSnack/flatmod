package lint

import (
	"bufio"
	"fmt"
	"strings"
)

// ScanPackage scans the first lines to see which package it is
func ScanPackage(scanner *bufio.Scanner) (string, error) {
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
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("scanning packages: %w", err)
	}

	return "", fmt.Errorf("scanning packages: empty scanner")
}

// ScanImports gets all import statements from a Java file and stops reading after the
// import block.
func ScanImports(scanner *bufio.Scanner) ([]string, error) {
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

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning imports: %w", err)
	}

	return imports, nil
}
