// Package architecture models declared foreign keys as a directed graph.
// Arrows point from the referencing (child) table to the referenced (parent).
package architecture

import (
	"sort"
	"strings"

	"github.com/j-verb/schemalens/internal/schema"
)

type Key struct {
	Name    string
	Primary int
	Foreign bool
}

type Entity struct {
	Name string
	Kind string
	// TableIndex is -1 when the referenced entity is outside the inspected catalog.
	TableIndex int
	Keys       []Key
}

type Pair struct {
	Sequence int
	From, To string
}

type Edge struct {
	Child, Parent      int
	ID                 int64
	Columns            []Pair
	OnDelete, OnUpdate string
}

type Graph struct {
	Nodes     []Entity
	Edges     []Edge
	adjacency [][]int
}

// Build creates one edge per declared foreign key (including composite keys).
// SQLite identifiers are case-insensitive for ASCII, while PostgreSQL's
// schema-qualified, quoted names are exact.
func Build(db schema.Database) Graph {
	var g Graph
	lookup := map[string]int{}
	canonical := func(name string) string {
		if db.Engine != "SQLite" {
			return name
		}
		return strings.Map(func(r rune) rune {
			if r >= 'A' && r <= 'Z' {
				return r + ('a' - 'A')
			}
			return r
		}, name)
	}
	for i, t := range db.Tables {
		n := Entity{Name: t.Name, Kind: t.Kind, TableIndex: i}
		for _, c := range t.Columns {
			key := Key{Name: c.Name, Primary: c.PrimaryKey}
			for _, fk := range t.ForeignKeys {
				if canonical(fk.From) == canonical(c.Name) {
					key.Foreign = true
					break
				}
			}
			if key.Primary > 0 || key.Foreign {
				n.Keys = append(n.Keys, key)
			}
		}
		lookup[canonical(t.Name)] = len(g.Nodes)
		g.Nodes = append(g.Nodes, n)
	}
	for child, t := range db.Tables {
		byID := map[int64]int{}
		for _, fk := range t.ForeignKeys {
			parent, ok := lookup[canonical(fk.Table)]
			if !ok {
				parent = len(g.Nodes)
				lookup[canonical(fk.Table)] = parent
				g.Nodes = append(g.Nodes, Entity{Name: fk.Table, Kind: "not inspected", TableIndex: -1})
			}
			ei, ok := byID[fk.ID]
			if !ok {
				ei = len(g.Edges)
				byID[fk.ID] = ei
				g.Edges = append(g.Edges, Edge{Child: child, Parent: parent, ID: fk.ID, OnDelete: fk.OnDelete, OnUpdate: fk.OnUpdate})
			}
			target := "(primary key)"
			if fk.To != nil {
				target = *fk.To
			} else {
				// SQLite REFERENCES table can omit the target columns.
				// Resolve them only when the inspected PK order is available.
				for _, key := range g.Nodes[parent].Keys {
					if key.Primary == fk.Sequence+1 {
						target = key.Name
						break
					}
				}
			}
			g.Edges[ei].Columns = append(g.Edges[ei].Columns, Pair{Sequence: fk.Sequence, From: fk.From, To: target})
		}
	}
	g.adjacency = make([][]int, len(g.Nodes))
	for i := range g.Edges {
		e := &g.Edges[i]
		sort.SliceStable(e.Columns, func(i, j int) bool { return e.Columns[i].Sequence < e.Columns[j].Sequence })
		g.adjacency[e.Child] = append(g.adjacency[e.Child], i)
		if e.Parent != e.Child {
			g.adjacency[e.Parent] = append(g.adjacency[e.Parent], i)
		}
	}
	return g
}

func (g Graph) Adjacent(node int) []int {
	if node < 0 || node >= len(g.adjacency) {
		return nil
	}
	return g.adjacency[node]
}

func (e Edge) Other(node int) int {
	if e.Child == node {
		return e.Parent
	}
	return e.Child
}

func Mapping(e Edge) string {
	var parts []string
	for _, p := range e.Columns {
		parts = append(parts, schema.OneLine(p.From)+" → "+schema.OneLine(p.To))
	}
	return strings.Join(parts, ", ")
}

func KeyLabel(key Key) string {
	badge := "FK"
	if key.Primary > 0 {
		badge = "PK"
		if key.Foreign {
			badge = "PK/FK"
		}
	}
	return badge + "  " + schema.OneLine(key.Name)
}

func EntityLines(n Entity) []string {
	lines := []string{schema.OneLine(n.Name), schema.OneLine(n.Kind)}
	for _, key := range n.Keys {
		lines = append(lines, KeyLabel(key))
	}
	return lines
}
