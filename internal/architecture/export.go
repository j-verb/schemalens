package architecture

import (
	"fmt"
	"strings"

	"github.com/j-verb/schemalens/internal/schema"
)

// Mermaid emits a flowchart-style ER diagram. A directed relationship is
// factual; minimum/maximum cardinality is intentionally not inferred.
func Mermaid(g Graph) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	b.WriteString("    %% Foreign keys point from child to parent. PK/FK = key columns.\n")
	for i, n := range g.Nodes {
		lines := EntityLines(n)
		for j := range lines {
			lines[j] = mermaidText(lines[j])
		}
		fmt.Fprintf(&b, "    n%d[\"%s\"]\n", i, strings.Join(lines, "<br/>"))
	}
	for _, e := range g.Edges {
		fmt.Fprintf(&b, "    n%d -->|\"%s\"| n%d\n", e.Child, mermaidText(Mapping(e)), e.Parent)
	}
	for i, n := range g.Nodes {
		if n.TableIndex < 0 {
			fmt.Fprintf(&b, "    style n%d stroke-dasharray: 5 5\n", i)
		}
	}
	return b.String()
}

// Mermaid supports numeric entity escapes of the form #NN;. Escape markup
// and delimiter characters from catalog labels, not the diagram grammar.
func mermaidText(s string) string {
	var b strings.Builder
	for _, r := range schema.OneLine(s) {
		switch r {
		case '#', '&', '"', '\'', '<', '>', '[', ']', '{', '}', '|', '`', '\\', '%', ';', ':':
			fmt.Fprintf(&b, "#%d;", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// DOT emits Graphviz source with synthetic node identifiers and quoted labels.
func DOT(g Graph) string {
	var b strings.Builder
	b.WriteString("digraph SchemaLens {\n  rankdir=LR;\n  graph [bgcolor=\"transparent\", nodesep=0.4, ranksep=0.8];\n  node [shape=box, style=\"rounded\", fontname=\"monospace\"];\n  edge [fontname=\"monospace\"];\n")
	for i, n := range g.Nodes {
		style := ""
		if n.TableIndex < 0 {
			style = ", style=\"rounded,dashed\""
		}
		fmt.Fprintf(&b, "  n%d [label=%s%s];\n", i, dotLabel(EntityLines(n)), style)
	}
	for _, e := range g.Edges {
		lines := []string{}
		for _, p := range e.Columns {
			lines = append(lines, schema.OneLine(p.From)+" → "+schema.OneLine(p.To))
		}
		fmt.Fprintf(&b, "  n%d -> n%d [label=%s];\n", e.Child, e.Parent, dotLabel(lines))
	}
	b.WriteString("}\n")
	return b.String()
}

func dotLabel(lines []string) string {
	escaped := make([]string, len(lines))
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"")
	for i, line := range lines {
		escaped[i] = replacer.Replace(schema.OneLine(line))
	}
	return "\"" + strings.Join(escaped, "\\n") + "\""
}
