package schema

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	db, err := Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Tables) != 5 {
		t.Fatalf("want five objects: %+v", db.Tables)
	}
	if !strings.Contains(Summary(db), "3 foreign keys") {
		t.Fatal(Summary(db))
	}
	for _, table := range db.Tables {
		if table.Name == "order_items" {
			if len(table.ForeignKeys) != 2 || table.Columns[0].PrimaryKey != 1 || table.Columns[1].PrimaryKey != 2 {
				t.Fatalf("bad composite metadata: %+v", table)
			}
			return
		}
	}
	t.Fatal("order_items missing")
}

func TestReadOnlyAndQuotedNames(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "example? #.sqlite")
	// Create the fixture at a simple path, then move it to a URI-sensitive filename.
	simple := filepath.Join(filepath.Dir(path), "fixture.sqlite")
	writer, err := sql.Open("sqlite", simple)
	if err != nil {
		t.Fatal(err)
	}
	_, err = writer.ExecContext(ctx, `CREATE TABLE "customer's data"(id INTEGER PRIMARY KEY);
CREATE TABLE child(id INTEGER REFERENCES "customer's data", x TEXT, y TEXT GENERATED ALWAYS AS (upper(x)) STORED);
CREATE INDEX child_idx ON child(lower(x) DESC) WHERE x IS NOT NULL;`)
	closeErr := writer.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if err = os.Rename(simple, path); err != nil {
		t.Fatal(err)
	}
	db, err := (SQLite{Path: path}).Inspect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Tables) != 2 {
		t.Fatalf("unexpected objects: %+v", db.Tables)
	}
	child := db.Tables[0]
	if child.Name != "child" || child.ForeignKeys[0].To != nil || child.Columns[2].Hidden != 3 || !child.Indexes[0].Partial || child.Indexes[0].Columns[0].CID != -2 {
		t.Fatalf("unexpected metadata: %+v", child)
	}
	ro, err := OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if _, err = ro.ExecContext(ctx, "CREATE TABLE forbidden (x)"); err == nil {
		t.Fatal("write succeeded")
	}
}

func TestMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	if _, err := (SQLite{Path: path}).Inspect(context.Background()); err == nil {
		t.Fatal("missing file succeeded")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("missing file was created: %v", err)
	}
}

func TestSafeText(t *testing.T) {
	if got := SafeText("a\x1b[31mb"); strings.Contains(got, "\x1b") {
		t.Fatal("escape leaked")
	}
}
