// Package analysis provides conservative, metadata-only database design checks.
// Findings are review candidates, not diagnoses or automatic migrations.
package analysis

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"

	"github.com/j-verb/schemalens/internal/architecture"
	"github.com/j-verb/schemalens/internal/schema"
)

const (
	Review = "review"
	Info   = "info"
)

type Finding struct {
	Code           string `json:"code"`
	Severity       string `json:"severity"`
	Table          string `json:"table"`
	Title          string `json:"title"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
	CandidateSQL   string `json:"candidate_sql,omitempty"`
}

type Report struct {
	Database    string    `json:"database"`
	Engine      string    `json:"engine"`
	ReviewCount int       `json:"review_count"`
	InfoCount   int       `json:"info_count"`
	Findings    []Finding `json:"findings"`
}

func (r Report) ForTable(name string) Report {
	out := Report{Database: r.Database, Engine: r.Engine, Findings: []Finding{}}
	for _, f := range r.Findings {
		if f.Table == name {
			out.add(f)
		}
	}
	return out
}

func (r *Report) add(f Finding) {
	r.Findings = append(r.Findings, f)
	if f.Severity == Review {
		r.ReviewCount++
	} else {
		r.InfoCount++
	}
}

// Inspect works solely on an already collected catalog snapshot.
func Inspect(db schema.Database) Report {
	r := Report{Database: db.Name, Engine: db.Engine, Findings: []Finding{}}
	graph := architecture.Build(db)
	for i, t := range db.Tables {
		ordinary := t.Kind == "table" || t.Kind == "partitioned table"
		pk := primaryKey(t)
		if ordinary && len(pk) == 0 {
			r.add(Finding{Code: "missing_primary_key", Severity: Review, Table: t.Name, Title: "No declared primary key",
				Evidence:       "The catalog does not list any primary-key columns.",
				Recommendation: "Review whether this table needs a stable row identifier. Staging and append-only tables may be intentional exceptions."})
		}
		for _, idx := range t.Indexes {
			if idx.Invalid {
				r.add(Finding{Code: "invalid_index", Severity: Review, Table: t.Name, Title: "Invalid index",
					Evidence:       fmt.Sprintf("Index %s is marked invalid by PostgreSQL.", idx.Name),
					Recommendation: "Check whether an index build failed or is still in progress. Review the server state before deciding whether to rebuild it."})
			}
		}
		if ordinary {
			// Deduplicate a proposed FK index when multiple constraints use the
			// same set of referencing columns.
			seen := map[string]bool{}
			for _, ei := range graph.Adjacent(i) {
				e := graph.Edges[ei]
				if e.Child != i {
					continue
				}
				var cols []string
				for _, p := range e.Columns {
					cols = append(cols, p.From)
				}
				identity := setKey(db.Engine, cols)
				if len(cols) > 0 && !seen[identity] && !covered(db.Engine, t, pk, cols) {
					r.add(Finding{Code: "fk_index_candidate", Severity: Review, Table: t.Name, Title: "Foreign-key index candidate",
						Evidence:       fmt.Sprintf("No valid, non-partial B-tree index (or SQLite rowid primary key) has (%s) as its leading key column set.", strings.Join(cols, ", ")),
						Recommendation: "Consider an index for joins and parent-key updates/deletes. First check table size, write overhead and representative EXPLAIN plans; this is not a measured bottleneck.",
						CandidateSQL:   indexSQL(db.Engine, t, cols)})
					seen[identity] = true
				}
				if graph.Nodes[e.Parent].TableIndex < 0 {
					r.add(Finding{Code: "target_not_inspected", Severity: Info, Table: t.Name, Title: "Referenced table not inspected",
						Evidence:       fmt.Sprintf("Foreign key #%d references %s, which is outside the loaded catalog.", e.ID, graph.Nodes[e.Parent].Name),
						Recommendation: "Inspect the referenced schema or check metadata visibility before drawing conclusions. This does not mean the foreign key is broken."})
				}
			}
		}
		// Only compare simple non-partial ordered index keys. This is an
		// overlap review, never a recommendation to drop an index.
		for a := range t.Indexes {
			x := t.Indexes[a]
			if !simpleIndex(db.Engine, x) || x.Unique {
				continue
			}
			for b := range t.Indexes {
				y := t.Indexes[b]
				if a == b || !simpleIndex(db.Engine, y) || !orderedPrefix(db.Engine, x, y) {
					continue
				}
				// Emit at most one candidate per nonunique index. When two
				// nonunique indexes are equal, report the pair only once.
				if len(x.Columns) == len(y.Columns) && !y.Unique && b < a {
					continue
				}
				r.add(Finding{Code: "index_overlap", Severity: Info, Table: t.Name, Title: "Potential index overlap",
					Evidence:       fmt.Sprintf("%s has the same ordered leading key columns and directions as %s.", x.Name, y.Name),
					Recommendation: "Compare full index definitions, collation, operator classes, INCLUDE columns, predicates and query usage. Both indexes may be useful; do not drop one based on this finding alone."})
				break
			}
		}
	}
	// Review findings first, stable catalog order within each severity.
	sort.SliceStable(r.Findings, func(i, j int) bool { return r.Findings[i].Severity == Review && r.Findings[j].Severity != Review })
	return r
}

func canonical(engine, value string) string {
	if engine != "SQLite" {
		return value
	}
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, value)
}

func setKey(engine string, cols []string) string {
	keys := make([]string, len(cols))
	for i, c := range cols {
		keys[i] = canonical(engine, c)
	}
	sort.Strings(keys)
	// Length-prefix prevents collisions when identifiers contain separators.
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%d:%s", len(k), k)
	}
	return b.String()
}

func primaryKey(t schema.Table) []schema.Column {
	var cols []schema.Column
	for _, c := range t.Columns {
		if c.PrimaryKey > 0 {
			cols = append(cols, c)
		}
	}
	sort.Slice(cols, func(i, j int) bool { return cols[i].PrimaryKey < cols[j].PrimaryKey })
	return cols
}

// A full, valid B-tree can potentially support equality predicates on a
// contiguous leading set of columns. Direction and order within that set
// need not match an FK declaration. This is not proof of planner usability.
func covered(engine string, t schema.Table, pk []schema.Column, cols []string) bool {
	for _, idx := range t.Indexes {
		if idx.Partial || idx.Invalid || len(idx.Columns) < len(cols) {
			continue
		}
		if engine == "PostgreSQL" && idx.Method != "btree" {
			continue
		}
		var prefix []string
		for _, c := range idx.Columns[:len(cols)] {
			if c.Name == nil || c.CID < 0 || c.Expression != "" {
				break
			}
			prefix = append(prefix, *c.Name)
		}
		if len(prefix) == len(cols) && setKey(engine, prefix) == setKey(engine, cols) {
			return true
		}
	}
	// SQLite's INTEGER PRIMARY KEY normally aliases rowid and has no
	// separate index. A non-alias PK has an index with origin pk.
	if engine == "SQLite" && len(cols) == 1 && len(pk) == 1 && strings.EqualFold(pk[0].Type, "INTEGER") && canonical(engine, cols[0]) == canonical(engine, pk[0].Name) {
		for _, idx := range t.Indexes {
			if idx.Origin == "pk" {
				return false
			}
		}
		return true
	}
	return false
}

func simpleIndex(engine string, idx schema.Index) bool {
	if idx.Partial || idx.Invalid || len(idx.Columns) == 0 {
		return false
	}
	if engine == "PostgreSQL" && idx.Method != "btree" {
		return false
	}
	for _, c := range idx.Columns {
		if c.Name == nil || c.CID < 0 || c.Expression != "" {
			return false
		}
	}
	return true
}

func orderedPrefix(engine string, x, y schema.Index) bool {
	if len(x.Columns) > len(y.Columns) {
		return false
	}
	for i, c := range x.Columns {
		d := y.Columns[i]
		if canonical(engine, *c.Name) != canonical(engine, *d.Name) || c.Descending != d.Descending {
			return false
		}
	}
	return true
}

func quote(s string) string { return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\"" }

func indexSQL(engine string, t schema.Table, cols []string) string {
	// Avoid generating terminal-copyable DDL when an identifier contains
	// control characters that would be changed by display sanitization.
	if schema.OneLine(t.Name) != t.Name {
		return ""
	}
	parts := make([]string, len(cols))
	for i, c := range cols {
		if schema.OneLine(c) != c {
			return ""
		}
		parts[i] = quote(c)
	}
	switch engine {
	case "PostgreSQL":
		// The PostgreSQL adapter obtains the canonical qualified table
		// name from pg_catalog.quote_ident for each identifier.
		return fmt.Sprintf("CREATE INDEX ON %s (%s);", t.Name, strings.Join(parts, ", "))
	case "SQLite":
		hash := sha256.Sum256([]byte(canonical(engine, t.Name) + "\x00" + setKey(engine, cols)))
		return fmt.Sprintf("CREATE INDEX %s ON %s (%s);", quote(fmt.Sprintf("sl_fk_%x", hash[:6])), quote(t.Name), strings.Join(parts, ", "))
	default:
		return ""
	}
}
