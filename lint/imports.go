package lint

import (
	"fmt"
	"strings"
)

func (p *JavaParser) parsePackage(buf string) (string, error) {
	if !strings.HasPrefix(buf, "package ") {
		return "", fmt.Errorf("statement does not start with \"package\"")
	}
	pkg := strings.TrimPrefix(buf, "package ")
	return pkg, nil
}

// parseImportClass parses a buffer and returns the import package + a boolean whether the buffer was actually
// an import statement
func (p *JavaParser) parseImportClass(buf string) (string, bool) {
	if !strings.HasPrefix(buf, "import ") {
		return "", false
	}

	// if static import
	buf = strings.TrimSpace(strings.TrimPrefix(buf, "import "))
	if strings.HasPrefix(buf, "static ") {
		buf = strings.TrimSpace(strings.TrimPrefix(buf, "static "))
		split := strings.Split(buf, ".")
		return strings.Join(split[:len(split)-1], "."), true
	}

	// if not static import
	return buf, true
}

/*
// ScanPackage scans the first lines to see which package it is
func ScanPackage(scanner *JavaParser) (string, error) {
	for scanner.Scanner.Scan() {
		stmt := strings.TrimSpace(scanner.Scanner.Text())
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
	if err := scanner.Scanner.Err(); err != nil {
		return "", fmt.Errorf("scanning packages: %w", err)
	}

	return "", fmt.Errorf("scanning packages: empty scanner")
}

// ScanImports gets all import statements from a Java file and stops reading after the
// import block.
func ScanImports(scanner *JavaParser) ([]string, error) {
	imports := make([]string, 0)
	for scanner.Scanner.Scan() {
		statements := strings.Split(scanner.Scanner.Text(), ";")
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

	if err := scanner.Scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning imports: %w", err)
	}

	return imports, nil
}
*/
