// Package compare produces directional, metadata-only schema differences.
package compare

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/j-verb/schemalens/internal/schema"
)

const (
	Added   = "added"
	Removed = "removed"
	Changed = "changed"
)

type Change struct {
	Kind   string `json:"kind"`
	Object string `json:"object"`
	Table  string `json:"table"`
	Name   string `json:"name"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

type Report struct {
	Engine  string   `json:"engine"`
	Before  string   `json:"before"`
	After   string   `json:"after"`
	Added   int      `json:"added"`
	Removed int      `json:"removed"`
	Changed int      `json:"changed"`
	Changes []Change `json:"changes"`
}

func (r *Report) add(c Change) {
	r.Changes = append(r.Changes, c)
	switch c.Kind {
	case Added:
		r.Added++
	case Removed:
		r.Removed++
	case Changed:
		r.Changed++
	}
}

func canonical(engine, s string) string {
	if engine != "SQLite" {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
}

type entry struct{ name, value string }

// compareEntries matches named metadata objects, not physical IDs.
func (r *Report) compareEntries(table, object string, before, after map[string]entry) {
	keys := make([]string, 0, len(before)+len(after))
	for k := range before {
		keys = append(keys, k)
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		a, aOK := before[k]
		b, bOK := after[k]
		switch {
		case !aOK:
			r.add(Change{Kind: Added, Object: object, Table: table, Name: b.name, After: b.value})
		case !bOK:
			r.add(Change{Kind: Removed, Object: object, Table: table, Name: a.name, Before: a.value})
		case a.value != b.value || a.name != b.name:
			r.add(Change{Kind: Changed, Object: object, Table: table, Name: b.name, Before: a.value, After: b.value})
		}
	}
}

func Compare(before, after schema.Database) (Report, error) {
	r := Report{Engine: before.Engine, Before: before.Name, After: after.Name, Changes: []Change{}}
	if err := Validate(before); err != nil {
		return r, fmt.Errorf("before snapshot: %w", err)
	}
	if err := Validate(after); err != nil {
		return r, fmt.Errorf("after snapshot: %w", err)
	}
	if before.Engine != after.Engine {
		return r, fmt.Errorf("cannot compare %s and %s; choose snapshots from the same engine", before.Engine, after.Engine)
	}
	a, b := map[string]schema.Table{}, map[string]schema.Table{}
	for _, t := range before.Tables {
		a[canonical(r.Engine, t.Name)] = t
	}
	for _, t := range after.Tables {
		b[canonical(r.Engine, t.Name)] = t
	}
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		old, aOK := a[k]
		new, bOK := b[k]
		if !aOK {
			r.add(Change{Kind: Added, Object: "table", Table: new.Name, Name: new.Name, After: tableDescription(new)})
			continue
		}
		if !bOK {
			r.add(Change{Kind: Removed, Object: "table", Table: old.Name, Name: old.Name, Before: tableDescription(old)})
			continue
		}
		if old.Kind != new.Kind || old.Name != new.Name || old.Schema != new.Schema {
			r.add(Change{Kind: Changed, Object: "table", Table: new.Name, Name: new.Name, Before: old.Name + " [" + old.Kind + "]", After: new.Name + " [" + new.Kind + "]"})
		}
		r.compareEntries(new.Name, "column", columns(r.Engine, old), columns(r.Engine, new))
		r.compareEntries(new.Name, "index", indexes(r.Engine, old), indexes(r.Engine, new))
		r.compareEntries(new.Name, "foreign key", foreignKeys(r.Engine, old), foreignKeys(r.Engine, new))
		// DDL captures CHECK, UNIQUE, view SQL and other catalog definitions
		// not represented by the structured fields. Exact text, not semantic diff.
		if old.DDL != new.DDL {
			r.add(Change{Kind: Changed, Object: "SQL definition", Table: new.Name, Name: "catalog SQL", Before: old.DDL, After: new.DDL})
		}
	}
	return r, nil
}

// Validate rejects malformed or ambiguous snapshot input. A valid empty
// catalog has an empty (not null) tables array.
func Validate(d schema.Database) error {
	if d.Engine != "SQLite" && d.Engine != "PostgreSQL" {
		return fmt.Errorf("unsupported or missing engine %q", d.Engine)
	}
	if d.Tables == nil {
		return fmt.Errorf("missing tables array; use SchemaLens --json catalog output")
	}
	seen := map[string]bool{}
	for _, t := range d.Tables {
		k := canonical(d.Engine, t.Name)
		if t.Name == "" || seen[k] {
			return fmt.Errorf("empty or duplicate table name %q", t.Name)
		}
		seen[k] = true
		if t.Kind == "" {
			return fmt.Errorf("missing object kind for %q", t.Name)
		}
		names := map[string]bool{}
		for _, c := range t.Columns {
			k := canonical(d.Engine, c.Name)
			if c.Name == "" || names[k] {
				return fmt.Errorf("empty or duplicate column in %q", t.Name)
			}
			names[k] = true
		}
		names = map[string]bool{}
		for _, idx := range t.Indexes {
			k := canonical(d.Engine, idx.Name)
			if idx.Name == "" || names[k] {
				return fmt.Errorf("empty or duplicate index in %q", t.Name)
			}
			names[k] = true
		}
	}
	return nil
}

func tableDescription(t schema.Table) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %d columns · %d indexes\n", t.Kind, len(t.Columns), len(t.Indexes))
	for _, c := range t.Columns {
		fmt.Fprintf(&b, "%s %s\n", c.Name, c.Type)
	}
	if t.DDL != "" {
		b.WriteString("\n" + t.DDL)
	}
	return strings.TrimSpace(b.String())
}

func columnValue(c schema.Column, ordinal int) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("Name: %q", c.Name), fmt.Sprintf("Position: %d", ordinal+1), fmt.Sprintf("Type: %q", c.Type), fmt.Sprintf("Declared NOT NULL: %t", c.NotNull))
	if c.PrimaryKey > 0 {
		parts = append(parts, fmt.Sprintf("Primary key position: %d", c.PrimaryKey))
	}
	if c.Default != nil {
		parts = append(parts, "Default/expression: "+*c.Default)
	}
	if c.Identity != "" {
		parts = append(parts, "Identity: "+c.Identity)
	}
	if c.Generated != "" {
		parts = append(parts, "Generated: "+c.Generated)
	}
	if c.Hidden != 0 {
		parts = append(parts, fmt.Sprintf("Hidden/generated code: %d", c.Hidden))
	}
	return strings.Join(parts, "\n")
}

func columns(engine string, t schema.Table) map[string]entry {
	out := map[string]entry{}
	for i, c := range t.Columns {
		out[canonical(engine, c.Name)] = entry{c.Name, columnValue(c, i)}
	}
	return out
}

func indexes(engine string, t schema.Table) map[string]entry {
	out := map[string]entry{}
	for _, idx := range t.Indexes {
		parts := []string{fmt.Sprintf("Name: %q", idx.Name), fmt.Sprintf("Unique: %t · Partial: %t · Invalid: %t", idx.Unique, idx.Partial, idx.Invalid), "Origin: " + idx.Origin}
		if idx.Method != "" {
			parts = append(parts, "Method: "+idx.Method)
		}
		for _, c := range idx.Columns {
			name := "(expression)"
			if c.Name != nil {
				name = *c.Name
			} else if c.CID == -1 {
				name = "(rowid)"
			}
			if c.Expression != "" {
				name = c.Expression
			}
			order := "ASC"
			if c.Descending {
				order = "DESC"
			}
			parts = append(parts, fmt.Sprintf("Key %d: %s %s", c.Position+1, name, order))
		}
		if idx.DDL != "" {
			parts = append(parts, "SQL: "+idx.DDL)
		}
		// CID is an engine-local physical column identifier, not logical metadata.
		out[canonical(engine, idx.Name)] = entry{idx.Name, strings.Join(parts, "\n")}
	}
	return out
}

// Group composite FKs by local ID only within a snapshot, then match by
// referencing-column tuple. IDs/OIDs can change across independent databases.
// If multiple constraints share that tuple, compare the multiset of definitions.
func foreignKeys(engine string, t schema.Table) map[string]entry {
	groups := map[int64][]schema.ForeignKey{}
	for _, f := range t.ForeignKeys {
		groups[f.ID] = append(groups[f.ID], f)
	}
	values := map[string][]string{}
	names := map[string]string{}
	for _, fs := range groups {
		sort.SliceStable(fs, func(i, j int) bool { return fs[i].Sequence < fs[j].Sequence })
		var sources, display, pairs []string
		for _, f := range fs {
			sources = append(sources, canonical(engine, f.From))
			display = append(display, f.From)
			target := "(implicit primary key)"
			if f.To != nil {
				target = *f.To
			}
			pairs = append(pairs, fmt.Sprintf("%q → %q.%q", f.From, f.Table, target))
		}
		kBytes, _ := json.Marshal(sources)
		k := string(kBytes)
		name := "(" + strings.Join(display, ", ") + ")"
		if old, ok := names[k]; !ok || name < old {
			names[k] = name
		}
		f := fs[0]
		values[k] = append(values[k], strings.Join(pairs, "\n")+"\nON DELETE "+f.OnDelete+" · ON UPDATE "+f.OnUpdate+" · MATCH "+f.Match)
	}
	out := map[string]entry{}
	for k, v := range values {
		sort.Strings(v)
		out[k] = entry{names[k], strings.Join(v, "\n---\n")}
	}
	return out
}

func Summary(r Report) string {
	return fmt.Sprintf("%d added · %d removed · %d changed", r.Added, r.Removed, r.Changed)
}

func Text(r Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SchemaLens comparison · %s\nBefore: %s\nAfter:  %s\n%s\n\n", schema.OneLine(r.Engine), schema.OneLine(r.Before), schema.OneLine(r.After), Summary(r))
	if len(r.Changes) == 0 {
		b.WriteString("No differences in the captured metadata.\n")
	}
	for _, c := range r.Changes {
		fmt.Fprintf(&b, "[%s] %s · %s · %s\n", strings.ToUpper(c.Kind), c.Object, schema.OneLine(c.Table), schema.OneLine(c.Name))
		if c.Kind != Added {
			fmt.Fprintf(&b, "Before:\n%s\n", schema.SafeText(c.Before))
		}
		if c.Kind != Removed {
			fmt.Fprintf(&b, "After:\n%s\n", schema.SafeText(c.After))
		}
		b.WriteByte('\n')
	}
	b.WriteString("Read-only metadata comparison; SQL definition differences are textual. No migrations are generated or applied.\n")
	return b.String()
}
