package tui

import (
	"fmt"
	"strings"

	"github.com/j-verb/schemalens/internal/schema"
	"github.com/mattn/go-runewidth"
)

// Column table uses aligned names and types in wide panes; the existing
// detailed listing remains available in narrow panes and preserves metadata.
func columnTable(t schema.Table, width int) string {
	if width < 48 {
		return wrapReview(schema.Columns(t), width)
	}
	nameWidth := max(14, width/3)
	typeWidth := max(12, width/4)
	flagWidth := width - nameWidth - typeWidth - 4
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", accent.Render(fmt.Sprintf("%-*s  %-*s  %s", nameWidth, "COLUMN", typeWidth, "TYPE", "ATTRIBUTES")))
	for _, c := range t.Columns {
		// Reuse the catalog report's exact attribute logic for each column.
		single := schema.Table{Columns: []schema.Column{c}, ForeignKeys: t.ForeignKeys}
		typ := schema.OneLine(c.Type)
		if typ == "" {
			typ = "(untyped)"
		}
		prefix := schema.OneLine(c.Name) + "  " + typ
		flags := strings.TrimSpace(strings.TrimPrefix(schema.Columns(single), prefix))
		names := strings.Split(wrapReview(schema.OneLine(c.Name), nameWidth), "\n")
		types := strings.Split(wrapReview(typ, typeWidth), "\n")
		attrs := strings.Split(wrapReview(flags, flagWidth), "\n")
		for i := 0; i < max(len(names), len(types), len(attrs)); i++ {
			n, ty, a := "", "", ""
			if i < len(names) {
				n = names[i]
			}
			if i < len(types) {
				ty = types[i]
			}
			if i < len(attrs) {
				a = attrs[i]
			}
			style := muted
			if c.PrimaryKey > 0 {
				style = keyPrimary
			} else if strings.HasPrefix(flags, "[FK") {
				style = keyForeign
			}
			b.WriteString("\n" + padCells(n, nameWidth) + "  " + sqlInk.Render(padCells(ty, typeWidth)) + "  " + style.Render(a))
		}
	}
	if len(t.Columns) == 0 {
		b.WriteString("No columns.")
	}
	return strings.TrimRight(b.String(), "\n")
}

func padCells(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-runewidth.StringWidth(s)))
}
