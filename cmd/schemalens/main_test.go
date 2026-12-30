package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/j-verb/schemalens/internal/schema"
)

func TestDemoJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"--demo", "--json"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	var d schema.Database
	if err := json.Unmarshal(out.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Tables) != 5 {
		t.Fatalf("unexpected objects: %d", len(d.Tables))
	}
}

func TestDemoText(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"--demo", "--text"}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "orders.customer_id → customers.customer_id") {
		t.Fatal(out.String())
	}
}

func TestConflictingFlags(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{"--demo", "--text", "--json"}, &out, &errOut); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresFlagValidation(t *testing.T) {
	for _, args := range [][]string{
		{"--demo", "--postgres"},
		{"--postgres", "other.sqlite"},
		{"--schema", "public", "--demo"},
	} {
		var out, errOut bytes.Buffer
		if err := run(args, &out, &errOut); err == nil {
			t.Errorf("expected validation error for %v", args)
		}
	}
}

func TestDiagramExports(t *testing.T) {
	for _, tc := range []struct{ flag, want string }{{"--mermaid", "flowchart LR"}, {"--dot", "digraph SchemaLens"}} {
		var out, errOut bytes.Buffer
		if err := run([]string{"--demo", tc.flag}, &out, &errOut); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), tc.want) || !strings.Contains(out.String(), "customer_id") {
			t.Fatal(out.String())
		}
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"--demo", "--mermaid", "--dot"}, &out, &errOut); err == nil {
		t.Fatal("expected conflicting output error")
	}
}
