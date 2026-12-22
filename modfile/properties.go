package modfile

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/JXSnack/flatmod/helper"
)

func FillProperties(file *File, text string, facet string) string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	text = strings.ReplaceAll(text, "%flatmod:dependency_properties%", formatDependencyProperties(file))
	text = strings.ReplaceAll(text, "%flatmod:root%", filepath.Base(wd))
	text = strings.ReplaceAll(text, "%flatmod:rootid%", formatModId(wd))
	text = strings.ReplaceAll(text, "%flatmod:group%", file.Group)
	return text
}

func formatDependencyProperties(file *File) string {
	b := strings.Builder{}

	for _, dep := range file.Dependencies {
		if dep.Indirect {
			continue
		}

		b.WriteString("dep_")
		b.WriteString(dep.Name())
		b.WriteString("=")
		b.WriteString(dep.Version.String())
		b.WriteString("\n")
	}

	return b.String()
}

func formatModId(wd string) string {
	// remove illegal characters
	id := helper.ReValidId.ReplaceAllString(filepath.Base(wd), "_")

	// replace capitals with lowercase and an underscore before
	id = helper.Capitals.ReplaceAllString(id, "_$1")
	id = strings.ToLower(id)

	return id
}
