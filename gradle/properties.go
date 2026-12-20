package gradle

import (
	"fmt"
	"strings"

	"github.com/JXSnack/flatmod/dependency"
)

func FillProperties(w *Workspace, text string) string {
	text = strings.ReplaceAll(text, "%flatmod:maven%", formatMavens(w, "    "))
	text = strings.ReplaceAll(text, "%flatmod:dependencies%", formatDependencies(w, "    ", w.Follow.Config.FacetPlatform))

	return text
}

func formatMavens(w *Workspace, prefix string) string {
	b := strings.Builder{}

	for _, maven := range w.File.Mavens {
		if maven.Indirect {
			continue
		}

		b.WriteString(prefix)
		b.WriteString("maven { url = ")
		b.WriteString(fmt.Sprintf("%q", maven.Link))
		b.WriteString(" }\n")
	}

	return b.String()
}

func formatDependencies(w *Workspace, prefix string, facet string) string {
	b := strings.Builder{}

	for _, dep := range w.File.Dependencies {
		if dep.Indirect {
			continue
		}

		b.WriteString(prefix)

		b.WriteString(FormatDependencyImpl(w.Follow.Config.Gradle.DependencyImpl, dep, facet))
		b.WriteString("\n")
	}

	return b.String()
}

func FormatDependencyImpl(depImpl string, dep dependency.Dependency, facet string) string {
	return fmt.Sprintf(depImpl, dep.Vendor.FormatGradle(dep.Link, facet))
}
