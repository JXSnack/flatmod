package cyclic

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/goccy/go-graphviz"
)

// DrawGraph draws an import graph to a PNG, with red cyclic package imports
func DrawGraph(baseGroup string, path string, nodes map[string][]string, cycles []Cycle) error {
	ctx := context.TODO()

	// make cyclic edges so that we can make them red later
	inCycle := map[[2]string]bool{}
	for _, cycle := range cycles {
		for i := 0; i+1 < len(cycle); i++ {
			inCycle[[2]string{cycle[i], cycle[i+1]}] = true
		}
	}

	// describe the graph in DOT language
	var b strings.Builder
	b.WriteString("digraph {\n rankdir=LR;\n node [shape=box];\n")
	for _, from := range slices.Sorted(maps.Keys(nodes)) {
		b.WriteString(fmt.Sprintf(" %q;\n", simplifyPackage(baseGroup, from)))

		for _, to := range nodes[from] {
			// ensure target exists
			if _, ok := nodes[to]; !ok || to == from {
				continue
			}

			// make node
			attrs := ""
			if inCycle[[2]string{from, to}] {
				attrs = " [color=red, penwidth=2]"
			}

			b.WriteString(fmt.Sprintf(" %q -> %q%s;\n", simplifyPackage(baseGroup, from), simplifyPackage(baseGroup, to), attrs))
		}
	}
	b.WriteString("}\n")

	// generate image
	graph, err := graphviz.ParseBytes([]byte(b.String()))
	if err != nil {
		return fmt.Errorf("parse graph: %w", err)
	}
	defer graph.Close()

	gv, err := graphviz.New(ctx)
	if err != nil {
		return fmt.Errorf("start graphviz: %w", err)
	}
	defer gv.Close()

	return gv.RenderFilename(ctx, graph, graphviz.PNG, path)
}

func simplifyPackage(baseGroup string, pkg string) string {
	return strings.TrimPrefix(pkg, baseGroup+".")
}
