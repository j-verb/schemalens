package analysis

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/j-verb/schemalens/internal/schema"
)

func ptr(s string) *string { return &s }
func ix(name string, cols ...string) schema.Index {
	idx := schema.Index{Name: name, Method: "btree"}
	for i, c := range cols {
		idx.Columns = append(idx.Columns, schema.IndexColumn{Name: ptr(c), CID: i, Position: i})
	}
	return idx
}
func has(r Report, code string) bool {
	for _, f := range r.Findings {
		if f.Code == code {
			return true
		}
	}
	return false
}
func count(r Report, code string) int {
	n := 0
	for _, f := range r.Findings {
		if f.Code == code {
			n++
		}
	}
	return n
}

func TestDemo(t *testing.T) {
	db, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r := Inspect(db)
	if r.ReviewCount != 1 || r.InfoCount != 0 || len(r.Findings) != 1 {
		t.Fatalf("unexpected findings: %+v", r)
	}
	f := r.Findings[0]
	if f.Code != "fk_index_candidate" || f.Table != "order_items" || !strings.Contains(f.CandidateSQL, `ON "order_items" ("product_id")`) {
		t.Fatalf("%+v", f)
	}
	if len(r.ForTable("customers").Findings) != 0 || r.ForTable("order_items").ReviewCount != 1 {
		t.Fatal("incorrect scope")
	}
}

func TestSQLiteCandidateWorksAndDoesNotExecuteAutomatically(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.ExecContext(ctx, `CREATE TABLE parent(id INTEGER PRIMARY KEY); CREATE TABLE "child""x" (id INTEGER PRIMARY KEY, "ref""id" INTEGER REFERENCES parent(id)); CREATE INDEX partial_idx ON "child""x"("ref""id") WHERE "ref""id" > 0;`); err != nil {
		t.Fatal(err)
	}
	d, err := schema.InspectSQLite(ctx, db, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	r := Inspect(d)
	if r.ReviewCount != 1 || !strings.Contains(r.Findings[0].CandidateSQL, `ON "child""x" ("ref""id")`) {
		t.Fatalf("%+v", r)
	}
	// Only the test, not the analyzer, applies its proposal to a disposable DB.
	if _, err = db.ExecContext(ctx, r.Findings[0].CandidateSQL); err != nil {
		t.Fatal(err)
	}
	d, err = schema.InspectSQLite(ctx, db, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if has(Inspect(d), "fk_index_candidate") {
		t.Fatal("new full index did not cover FK")
	}
}

func TestCompositeCoverage(t *testing.T) {
	child := schema.Table{Name: "public.child", Kind: "table", Columns: []schema.Column{{Name: "id", PrimaryKey: 1}}, ForeignKeys: []schema.ForeignKey{
		{ID: 1, Sequence: 0, Table: "public.parent", From: "a"},
		{ID: 1, Sequence: 1, Table: "public.parent", From: "b"},
		{ID: 2, Sequence: 0, Table: "public.parent", From: "b"},
		{ID: 2, Sequence: 1, Table: "public.parent", From: "a"},
	}}
	parent := schema.Table{Name: "public.parent", Kind: "table", Columns: []schema.Column{{Name: "id", PrimaryKey: 1}}}
	tests := []struct {
		name  string
		index schema.Index
		want  bool
	}{
		{"reversed leading set", ix("cover", "b", "a", "extra"), false},
		{"non-leading", ix("wrong", "extra", "a", "b"), true},
		{"partial", func() schema.Index { x := ix("partial", "a", "b"); x.Partial = true; return x }(), true},
		{"invalid", func() schema.Index { x := ix("invalid", "a", "b"); x.Invalid = true; return x }(), true},
		{"non-btree", func() schema.Index { x := ix("hash", "a", "b"); x.Method = "hash"; return x }(), true},
		{"expression", func() schema.Index { x := ix("expr", "a", "b"); x.Columns[0].Expression = "lower(a)"; return x }(), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			child.Indexes = []schema.Index{tc.index}
			r := Inspect(schema.Database{Engine: "PostgreSQL", Tables: []schema.Table{child, parent}})
			if has(r, "fk_index_candidate") != tc.want {
				t.Fatalf("%+v", r)
			}
			if tc.want && count(r, "fk_index_candidate") != 1 {
				t.Fatal("candidate duplicated")
			}
			if tc.index.Invalid && !has(r, "invalid_index") {
				t.Fatal("missing invalid index finding")
			}
		})
	}
}

func TestProtectedIndexesAndMissingPrimaryKey(t *testing.T) {
	a := ix("short", "a")
	b := ix("long", "a", "b")
	unique := ix("unique", "a")
	unique.Unique = true
	partial := ix("partial", "a")
	partial.Partial = true
	r := Inspect(schema.Database{Engine: "PostgreSQL", Tables: []schema.Table{
		{Name: "x", Kind: "table", Indexes: []schema.Index{a, b, unique, partial}},
		{Name: "v", Kind: "view"}, {Name: "m", Kind: "materialized view"}, {Name: "f", Kind: "foreign table"},
	}})
	if count(r, "missing_primary_key") != 1 || count(r, "index_overlap") != 1 {
		t.Fatalf("%+v", r)
	}
	for _, f := range r.Findings {
		if strings.Contains(f.CandidateSQL, "DROP") {
			t.Fatal("destructive proposal")
		}
	}
}

func TestSQLiteRowidAndOutsideTarget(t *testing.T) {
	r := Inspect(schema.Database{Engine: "SQLite", Tables: []schema.Table{
		{Name: "child", Kind: "table", Columns: []schema.Column{{Name: "id", Type: "INTEGER", PrimaryKey: 1}}, ForeignKeys: []schema.ForeignKey{{Table: "missing", From: "ID"}}},
	}})
	if r.ReviewCount != 0 || r.InfoCount != 1 || !has(r, "target_not_inspected") {
		t.Fatalf("%+v", r)
	}
}
