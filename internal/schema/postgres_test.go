package schema

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func TestPostgreSQLCaseSensitiveRelationships(t *testing.T) {
	target := "id"
	d := Database{Engine: "PostgreSQL", Tables: []Table{
		{Name: "public.child", ForeignKeys: []ForeignKey{{Table: `public."Parent"`, From: "fk", To: &target}}},
	}}
	if got := Relationships(d, `public."Parent"`); !strings.Contains(got, "public.child.fk") {
		t.Fatal(got)
	}
	if got := Relationships(d, `public."parent"`); got != "No declared foreign keys." {
		t.Fatal(got)
	}
}

// Opt-in integration test: use a disposable PostgreSQL database. This creates
// and drops uniquely named schemas for fixtures; the inspector itself is read-only.
func TestPostgresIntegration(t *testing.T) {
	if os.Getenv("SCHEMALENS_PG_TEST") != "1" {
		t.Skip("set SCHEMALENS_PG_TEST=1 with PG* environment variables for a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", "application_name=schemalens_test connect_timeout=10")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ns := fmt.Sprintf("schemalens_test_%d", time.Now().UnixNano())
	q := pq.QuoteIdentifier(ns)
	other := pq.QuoteIdentifier(ns + "_other")
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA "+q); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DROP SCHEMA " + q + " CASCADE")
	if _, err := db.ExecContext(ctx, "CREATE SCHEMA "+other); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DROP SCHEMA " + other + " CASCADE")
	ddl := fmt.Sprintf(`
CREATE TABLE %[1]s.parent(a integer,b integer,PRIMARY KEY(a,b));
CREATE TABLE %[2]s.child(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 a integer,b integer, email text,
 len integer GENERATED ALWAYS AS (length(email)) STORED,
 CONSTRAINT positive_a CHECK(a>0),
 FOREIGN KEY(a,b) REFERENCES %[1]s.parent(a,b) ON DELETE CASCADE
);
CREATE INDEX child_expr ON %[2]s.child (lower(email) DESC) WHERE email IS NOT NULL;
CREATE VIEW %[2]s.summary AS SELECT id FROM %[2]s.child;
CREATE MATERIALIZED VIEW %[2]s.saved_summary AS SELECT id FROM %[2]s.child WITH NO DATA;
`, other, q)
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		t.Fatal(err)
	}
	result, err := InspectPostgres(ctx, db, ns)
	if err != nil {
		t.Fatal(err)
	}
	if result.Engine != "PostgreSQL" || len(result.Tables) != 3 {
		t.Fatalf("wrong objects: %+v", result)
	}
	var child *Table
	for i := range result.Tables {
		if result.Tables[i].Name == ns+".child" {
			child = &result.Tables[i]
		}
	}
	if child == nil {
		t.Fatal("missing child")
	}
	if len(child.ForeignKeys) != 2 || child.ForeignKeys[0].Table != ns+"_other.parent" || child.ForeignKeys[1].Sequence != 1 || child.ForeignKeys[0].OnDelete != "CASCADE" {
		t.Fatalf("wrong foreign keys: %+v", child.ForeignKeys)
	}
	if child.Columns[0].Identity != "a" || child.Columns[0].PrimaryKey != 1 || child.Columns[4].Generated != "s" {
		t.Fatalf("wrong columns: %+v", child.Columns)
	}
	if !strings.Contains(child.DDL, "CHECK") {
		t.Fatal(child.DDL)
	}
	found := false
	for _, idx := range child.Indexes {
		if idx.Name == "child_expr" {
			found = true
			if !idx.Partial || len(idx.Columns) != 1 || !idx.Columns[0].Descending || !strings.Contains(idx.Columns[0].Expression, "lower") {
				t.Fatalf("wrong expression index: %+v", idx)
			}
		}
	}
	if !found {
		t.Fatal("missing expression index")
	}
}
