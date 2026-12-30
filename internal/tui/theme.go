package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// Shared visual palette, matching the companion Codelex application's SQL theme.
var (
	accent       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#087853", Dark: "#54D6A1"})
	muted        = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#52616D", Dark: "#A1AEBB"})
	borderInk    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#A7B5BC", Dark: "#405261"})
	tabInk       = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#40515C", Dark: "#B5C0C9"})
	activeTab    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.AdaptiveColor{Light: "#087853", Dark: "#17664C"})
	selected     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#123A48", Dark: "#E8F7FF"}).Background(lipgloss.AdaptiveColor{Light: "#D9EAF0", Dark: "#20475D"})
	sqlInk       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#7033A8", Dark: "#C8A0FF"})
	codeInk      = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#1B3547", Dark: "#DAE8F2"}).Background(lipgloss.AdaptiveColor{Light: "#EDF2F5", Dark: "#17232E"})
	keyPrimary   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#8A5115", Dark: "#F4C77D"})
	keyForeign   = accent
	removedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#B42318", Dark: "#F28B82"})
)

// fitLine works with styled terminal strings; cap width before padding.
func fitLine(s string, w int) string {
	w = max(1, w)
	s = lipgloss.NewStyle().MaxWidth(w).MaxHeight(1).Render(s)
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

func themePanel(title, content string, inner, rows int, compact bool) string {
	inner = max(1, inner)
	rows = max(1, rows)
	lines := strings.Split(content, "\n")
	var b strings.Builder
	if compact {
		b.WriteString(fitLine(accent.Render(runewidth.Truncate(title, inner, "…")), inner))
	} else {
		// Outer width is inner+4, with a cell of padding at each edge.
		title = runewidth.Truncate(title, max(1, inner-2), "…")
		b.WriteString(borderInk.Render("╭─ ") + accent.Render(title) + borderInk.Render(" "+strings.Repeat("─", max(0, inner-1-runewidth.StringWidth(title)))+"╮"))
	}
	for i := 0; i < rows; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		b.WriteByte('\n')
		if compact {
			b.WriteString(fitLine(line, inner))
		} else {
			b.WriteString(borderInk.Render("│") + " " + fitLine(line, inner) + " " + borderInk.Render("│"))
		}
	}
	if !compact {
		b.WriteString("\n" + borderInk.Render("╰"+strings.Repeat("─", inner+2)+"╯"))
	}
	return b.String()
}

func themeTabs(labels []string, active, width int) string {
	size := len(labels) - 1
	for _, s := range labels {
		size += runewidth.StringWidth(s)
	}
	padding := 0
	if size+2*len(labels) <= width {
		padding = 1
	}
	items := make([]string, len(labels))
	for i, s := range labels {
		style := tabInk
		if i == active {
			style = activeTab
		}
		items[i] = style.Padding(0, padding).Render(s)
	}
	return strings.Join(items, " ")
}

func codePanel(s string, width int) string {
	width = max(1, width)
	pad := 0
	if width > 4 {
		pad = 1
	}
	var rows []string
	for _, line := range strings.Split(wrap(s, max(1, width-2*pad)), "\n") {
		rows = append(rows, codeInk.Width(width).Render(strings.Repeat(" ", pad)+line))
	}
	return strings.Join(rows, "\n")
}

func positionLabel(label string, index, total int) string {
	if total == 0 {
		return label + " · 0"
	}
	return fmt.Sprintf("%s · %d/%d", label, index+1, total)
}
