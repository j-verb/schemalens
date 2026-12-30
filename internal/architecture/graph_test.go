package architecture

import (
	"context"
	"strings"
	"testing"

	"github.com/j-verb/schemalens/internal/schema"
)

func TestDemoGraph(t *testing.T) {
	db, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	g := Build(db)
	if len(g.Nodes) != 5 || len(g.Edges) != 3 {
		t.Fatalf("%d nodes, %d edges", len(g.Nodes), len(g.Edges))
	}
	if len(g.Adjacent(0)) != 1 || len(g.Adjacent(1)) != 2 {
		t.Fatalf("unexpected adjacency: %v", g.adjacency)
	}
	for _, e := range g.Edges {
		if g.Nodes[e.Child].Name == "orders" && g.Nodes[e.Parent].Name == "customers" {
			return
		}
	}
	t.Fatal("missing orders → customers")
}

func TestCompositeImplicitAndExternal(t *testing.T) {
	g := Build(schema.Database{Engine: "SQLite", Tables: []schema.Table{
		{Name: "Parent", Columns: []schema.Column{{Name: "first", PrimaryKey: 1}, {Name: "second", PrimaryKey: 2}}},
		{Name: "child", Columns: []schema.Column{{Name: "x", PrimaryKey: 1}, {Name: "y"}}, ForeignKeys: []schema.ForeignKey{
			{ID: 0, Sequence: 1, Table: "parent", From: "y"},
			{ID: 0, Sequence: 0, Table: "PARENT", From: "x"},
			{ID: 1, Sequence: 0, Table: "external", From: "x"},
			{ID: 2, Sequence: 0, Table: "child", From: "x"},
		}},
	}})
	if len(g.Nodes) != 3 || len(g.Edges) != 3 {
		t.Fatalf("bad graph: %+v", g)
	}
	e := g.Edges[0]
	if e.Child != 1 || e.Parent != 0 || Mapping(e) != "x → first, y → second" {
		t.Fatalf("bad composite mapping: %+v", e)
	}
	if !g.Nodes[1].Keys[0].Foreign || g.Nodes[1].Keys[0].Primary != 1 {
		t.Fatal("PK/FK badge missing")
	}
	if g.Nodes[2].TableIndex != -1 || len(g.Adjacent(1)) != 3 || g.Edges[2].Other(1) != 1 {
		t.Fatalf("bad external/self relationship: %+v", g)
	}
}

func TestPostgreSQLQualifiedNames(t *testing.T) {
	id := "id"
	g := Build(schema.Database{Engine: "PostgreSQL", Tables: []schema.Table{
		{Name: `a."Parent"`}, {Name: "a.parent"},
		{Name: "b.child", ForeignKeys: []schema.ForeignKey{{Table: `a."Parent"`, From: "pid", To: &id}, {ID: 1, Table: "missing.parent", From: "pid", To: &id}}},
	}})
	if len(g.Nodes) != 4 || g.Edges[0].Parent != 0 || g.Edges[1].Parent != 3 {
		t.Fatalf("bad qualified names: %+v", g)
	}
}

func TestExport(t *testing.T) {
	parent := `p"<x>|#`
	id := "id"
	g := Build(schema.Database{Engine: "SQLite", Tables: []schema.Table{
		{Name: parent, Kind: "table", Columns: []schema.Column{{Name: id, PrimaryKey: 1}}},
		{Name: `child\q`, Kind: "table", Columns: []schema.Column{{Name: "fk"}}, ForeignKeys: []schema.ForeignKey{{Table: parent, From: "fk", To: &id}}},
	}})
	mmd, dot := Mermaid(g), DOT(g)
	for _, want := range []string{"flowchart LR", "n1 -->|\"fk → id\"| n0", "PK  id", "FK  fk", "#34;#60;x#62;#124;#35;"} {
		if !strings.Contains(mmd, want) {
			t.Errorf("Mermaid missing %q:\n%s", want, mmd)
		}
	}
	for _, want := range []string{"digraph SchemaLens", "n1 -> n0", "PK  id", "FK  fk", `p\"<x>|#`, `child\\q`} {
		if !strings.Contains(dot, want) {
			t.Errorf("DOT missing %q:\n%s", want, dot)
		}
	}
	if strings.Count(mmd, "-->") != 1 || strings.Count(dot, " -> ") != 1 {
		t.Fatal("wrong number of edges")
	}
}

func TestEmptyExports(t *testing.T) {
	g := Build(schema.Database{})
	if !strings.HasPrefix(Mermaid(g), "flowchart LR") || !strings.HasSuffix(DOT(g), "}\n") {
		t.Fatal("invalid empty export")
	}
}
