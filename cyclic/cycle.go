package cyclic

import (
	"maps"
	"slices"

	"gonum.org/v1/gonum/graph/simple"
	"gonum.org/v1/gonum/graph/topo"
)

// Cycle is a type that represents how a cycle was identified.
type Cycle []string

// FindCycles finds nodes that eventually link back on each other (cyclic nodes)
func FindCycles(nodes map[string][]string) []Cycle {
	g := simple.NewDirectedGraph()

	// assign ids to packages
	names := slices.Sorted(maps.Keys(nodes))
	ids := make(map[string]int, len(names))
	for i, name := range names {
		ids[name] = i
		g.AddNode(simple.Node(i))
	}

	// set graph edges
	for from, imports := range nodes {
		for _, to := range imports {
			toID, ok := ids[to]
			if !ok || to == from {
				continue
			}
			g.SetEdge(g.NewEdge(simple.Node(ids[from]), simple.Node(toID)))
		}
	}

	// find groups
	var cycles []Cycle
	for _, component := range topo.TarjanSCC(g) {
		if len(component) < 2 {
			continue
		}

		group := make([]string, len(component))
		for i, node := range component {
			group[i] = names[node.ID()]
		}
		slices.Sort(group)
		cycles = append(cycles, group)
	}

	// ensure consistent error order
	slices.SortFunc(cycles, func(a, b Cycle) int {
		return slices.Compare(a, b)
	})

	return cycles
}
