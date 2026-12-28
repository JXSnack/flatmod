package lint

import (
	"strings"

	"github.com/flatmod/flatmod/cyclic"
	"github.com/flatmod/flatmod/helper"
)

// Lint lints the given files and returns a list of errors
func Lint(files []File) []string {
	errs := make([]string, 0)

	// cyclic import checking
	packageAccess := GetPackagesFromFiles(files)
	if !helper.IgnoreCycles {
		cycles := cyclic.FindCycles(packageAccess)
		for _, cycle := range cycles {
			fmtErr := strings.Builder{}
			fmtErr.WriteString("package ")
			fmtErr.WriteString(cycle.Origin())
			fmtErr.WriteString("\n")

			for i, part := range cycle[1:] {
				fmtErr.WriteString("\timports ")
				fmtErr.WriteString(part)

				// if last (2 because we start at 1 + accounting that len itself starts at 1)
				if i == len(cycle)-2 {
					fmtErr.WriteString(": import cycle not allowed")
				}
				fmtErr.WriteString("\n")
			}

			errs = append(errs, fmtErr.String())
		}
	}

	return errs
}
