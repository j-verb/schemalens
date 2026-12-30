package compare

import (
	"context"
	"strings"
	"testing"

	"github.com/j-verb/schemalens/internal/schema"
)

func TestDemo(t *testing.T) {
	a, b, err := Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Added != 3 || r.Removed != 2 || r.Changed != 1 {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"phone", "shipments", "orders_customer_idx", "order_summary", "orders_by_customer_date"} {
		if !strings.Contains(Text(r), want) {
			t.Fatal(want)
		}
	}
	reverse, err := Compare(b, a)
	if err != nil {
		t.Fatal(err)
	}
	if reverse.Added != r.Removed || reverse.Removed != r.Added || reverse.Changed != r.Changed {
		t.Fatal(reverse)
	}
}

func TestStableForeignKeyIDsAndIndexPhysicalIDs(t *testing.T) {
	id := "id"
	mk := func(fkID int64, cid int) schema.Database {
		return schema.Database{Engine: "PostgreSQL", Tables: []schema.Table{
			{Name: "public.child", Kind: "table", Columns: []schema.Column{{Name: "id", Type: "int"}}, Indexes: []schema.Index{{Name: "idx", Columns: []schema.IndexColumn{{Name: &id, CID: cid}}}}, ForeignKeys: []schema.ForeignKey{{ID: fkID, Sequence: 1, From: "b", Table: "public.parent", To: &id}, {ID: fkID, Sequence: 0, From: "a", Table: "public.parent", To: &id}}},
		}}
	}
	a, b := mk(1, 2), mk(99999, 9)
	r, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Changes) != 0 {
		t.Fatal(r)
	}
	b.Tables[0].ForeignKeys[0].OnDelete = "CASCADE"
	b.Tables[0].ForeignKeys[1].OnDelete = "CASCADE"
	r, err = Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Changed != 1 || r.Changes[0].Object != "foreign key" || !strings.Contains(r.Changes[0].After, "CASCADE") {
		t.Fatal(r)
	}
}

func TestColumnAndDefinitionChanges(t *testing.T) {
	def := "0"
	a := schema.Database{Engine: "SQLite", Tables: []schema.Table{{Name: "t", Kind: "table", DDL: "CREATE TABLE t(x INTEGER)", Columns: []schema.Column{{Name: "x", Type: "INTEGER"}}}}}
	b := schema.Database{Engine: "SQLite", Tables: []schema.Table{{Name: "T", Kind: "table", DDL: "CREATE TABLE T(x TEXT DEFAULT 0)", Columns: []schema.Column{{Name: "x", Type: "TEXT", Default: &def, NotNull: true, PrimaryKey: 1}}}}}
	r, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if r.Changed != 3 || r.Added != 0 || r.Removed != 0 {
		t.Fatal(r)
	}
	for _, c := range r.Changes {
		if c.Object == "column" && !strings.Contains(c.After, "Default/expression: 0") {
			t.Fatal(c)
		}
	}
}

func TestInvalidSnapshots(t *testing.T) {
	empty := schema.Database{Engine: "SQLite", Tables: []schema.Table{}}
	for _, d := range []schema.Database{{Engine: "SQLite"}, {Engine: "PostgreSQL", Tables: []schema.Table{}}, {Engine: "SQLite", Tables: []schema.Table{{Name: "x", Kind: "table"}, {Name: "X", Kind: "table"}}}} {
		if _, err := Compare(empty, d); err == nil {
			t.Fatalf("accepted %+v", d)
		}
	}
	r, err := Compare(empty, empty)
	if err != nil || len(r.Changes) != 0 || r.Changes == nil {
		t.Fatalf("%+v %v", r, err)
	}
}
