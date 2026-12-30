package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/j-verb/schemalens/internal/compare"
)

func TestCompareCLI(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"compare", "--demo", "--json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	var r compare.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Added != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "schema.json")
	out.Reset()
	if err := run([]string{"--demo", "--json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run([]string{"compare", "--snapshots", p, p}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "No differences") {
		t.Fatal(out.String())
	}
	for _, a := range [][]string{{"compare", "--demo", "--snapshots"}, {"compare", "--demo", "--json", "--tui"}, {"compare", p}} {
		if err := run(a, &out, &errOut); err == nil {
			t.Fatal(a)
		}
	}
}

func TestCompareSQLiteFilesReadOnly(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "before.db"), filepath.Join(dir, "after.db")}
	originals := [][]byte{}
	for i, p := range paths {
		db, err := sql.Open("sqlite", p)
		if err != nil {
			t.Fatal(err)
		}
		ddl := "CREATE TABLE example(id INTEGER PRIMARY KEY)"
		if i == 1 {
			ddl = "CREATE TABLE example(id INTEGER PRIMARY KEY, note TEXT)"
		}
		if _, err = db.Exec(ddl); err != nil {
			db.Close()
			t.Fatal(err)
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		originals = append(originals, b)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"compare", paths[0], paths[1]}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "[ADDED] column · example · note") {
		t.Fatal(out.String())
	}
	for i, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(b, originals[i]) {
			t.Fatalf("database changed: %s", p)
		}
	}
}
