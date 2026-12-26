package lint

import (
	"bufio"
	"io"
	"strings"
)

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
