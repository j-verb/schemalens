package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/schemalens/internal/architecture"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/mattn/go-runewidth"
)

var (
	keyPrimary = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#80520A", Dark: "#E5B86C"}).Bold(true)
	keyForeign = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#126C46", Dark: "#8FD6AF"}).Bold(true)
)

func (m model) architectureView(width int) string {
	node := m.graph.Nodes[m.cursor]
	links := m.graph.Adjacent(m.cursor)
	if len(links) == 0 {
		return strings.Join([]string{
			accent.Render("Architecture"),
			"",
			entityCard(node, width, true),
			"",
			muted.Render(wrap("No declared foreign keys connect this object to another inspected table.", width)),
		}, "\n")
	}
	e := m.graph.Edges[links[m.edge]]
	child, parent := m.graph.Nodes[e.Child], m.graph.Nodes[e.Parent]
	heading := fmt.Sprintf("Architecture · link %d/%d", m.edge+1, len(links))
	var b strings.Builder
	b.WriteString(accent.Render(wrap(heading, width)) + "\n")
	b.WriteString(muted.Render(wrap("FK points from child to parent", width)) + "\n\n")
	if width >= 58 {
		boxWidth := (width - 10) / 2
		a := entityCard(child, boxWidth, e.Child == m.cursor)
		z := entityCard(parent, boxWidth, e.Parent == m.cursor)
		arrow := keyForeign.Render(" ── FK ─▶ ")
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, a, "\n"+arrow, z))
	} else {
		b.WriteString(entityCard(child, width, e.Child == m.cursor))
		b.WriteString("\n" + keyForeign.Render("      │ FK") + "\n" + keyForeign.Render("      ▼") + "\n")
		b.WriteString(entityCard(parent, width, e.Parent == m.cursor))
	}
	b.WriteString("\n\n" + accent.Render("Column mapping") + "\n")
	for _, p := range e.Columns {
		b.WriteString(wrap(schema.OneLine(p.From)+" → "+schema.OneLine(p.To), width) + "\n")
	}
	b.WriteString("\n" + muted.Render(wrap("Delete: "+schema.OneLine(e.OnDelete)+" · Update: "+schema.OneLine(e.OnUpdate), width)))
	other := m.graph.Nodes[e.Other(m.cursor)]
	if other.TableIndex < 0 {
		b.WriteString("\n" + muted.Render(wrap("Target is outside this inspection; navigation unavailable.", width)))
	} else if e.Child == e.Parent {
		b.WriteString("\n" + muted.Render("Self-reference"))
	} else {
		b.WriteString("\n" + muted.Render(wrap("Enter: open "+schema.OneLine(other.Name), width)))
	}
	return b.String()
}

func entityCard(n architecture.Entity, width int, focused bool) string {
	// A narrow tmux pane still gets a readable card without clipping long names.
	contentWidth := max(1, width-2)
	fit := func(s string) string { return runewidth.Truncate(s, contentWidth, "…") }
	title := fit(schema.OneLine(n.Name))
	if focused {
		title = accent.Render(title)
	}
	lines := []string{title, muted.Render(fit(schema.OneLine(n.Kind)))}
	for _, key := range n.Keys {
		badge := "FK"
		if key.Primary > 0 {
			badge = "PK"
			if key.Foreign {
				badge = "PK/FK"
			}
		}
		nameWidth := max(0, contentWidth-runewidth.StringWidth(badge)-2)
		name := runewidth.Truncate(schema.OneLine(key.Name), nameWidth, "…")
		styled := keyForeign.Render(badge)
		if key.Primary > 0 {
			styled = keyPrimary.Render(badge)
		}
		lines = append(lines, styled+"  "+name)
	}
	if len(n.Keys) == 0 && n.TableIndex >= 0 {
		lines = append(lines, muted.Render(fit("No PK/FK columns")))
	}
	base := lipgloss.NewStyle().Width(contentWidth).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.AdaptiveColor{Light: "#A1A9B3", Dark: "#465569"})
	if focused {
		base = base.BorderForeground(lipgloss.AdaptiveColor{Light: "#245C9C", Dark: "#91C5F4"})
	}
	return base.Render(strings.Join(lines, "\n"))
}
