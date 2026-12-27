package lint

import (
	"slices"
	"strings"

	"github.com/JXSnack/flatmod/cyclic"
	"github.com/JXSnack/flatmod/helper"
	"github.com/JXSnack/flatmod/modfile"
)

// Lint lints the given files and returns a list of errors
func Lint(files []File) []string {
	errs := make([]string, 0)

	// cyclic import checking
	// note all package accesses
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

	// check for cyclic imports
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

// LintModfile uses Lint but removes a little boilerplate
func LintModfile(file *modfile.File, wd string) ([]string, error) {
	javaFiles, err := FindFiles(file, wd)
	if err != nil {
		return nil, err
	}

	return Lint(javaFiles), nil
}
