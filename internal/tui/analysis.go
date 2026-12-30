package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/schemalens/internal/analysis"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/mattn/go-runewidth"
)

func (m model) analysisView(width int) string {
	report := m.review
	scope := "All objects"
	scoped := !m.allFindings && m.cursor >= 0 && len(m.db.Tables) > 0
	if scoped {
		scope = schema.OneLine(m.db.Tables[m.cursor].Name)
		report = m.review.ForTable(m.db.Tables[m.cursor].Name)
	}
	var b strings.Builder
	b.WriteString(accent.Render(wrapReview("Analysis · "+scope, width)) + "\n")
	summary := analysis.Summary(report)
	if scoped {
		summary += " | Total: " + analysis.Summary(m.review)
	}
	b.WriteString(muted.Render(wrapReview(summary, width)) + "\n")
	b.WriteString(muted.Render(wrapReview("Metadata only · a: toggle all/table", width)) + "\n\n")
	if len(report.Findings) == 0 {
		b.WriteString(wrapReview("No findings from the implemented checks. This does not guarantee good design.", width))
		return b.String()
	}
	for i, f := range report.Findings {
		if i > 0 {
			b.WriteString("\n\n")
		}
		style := accent
		if f.Severity == analysis.Review {
			style = keyPrimary
		}
		b.WriteString(style.Render(wrapReview("["+strings.ToUpper(f.Severity)+"] "+schema.OneLine(f.Title), width)) + "\n")
		b.WriteString(muted.Render(wrapReview(schema.OneLine(f.Table), width)) + "\n\n")
		b.WriteString(wrapReview(schema.OneLine(f.Evidence), width) + "\n\n")
		b.WriteString(wrapReview(schema.OneLine(f.Recommendation), width))
		if f.CandidateSQL != "" {
			b.WriteString("\n\n" + accent.Render(wrapReview("Candidate SQL (review only):", width)) + "\n")
			// Keep SQL text intact rather than collapsing whitespace inside
			// quoted identifiers. Use CLI output for copyable statements.
			b.WriteString(codePanel(schema.OneLine(f.CandidateSQL), width))
		}
	}
	return b.String()
}

// Wrap prose on spaces where possible; fall back to cell-width wrapping
// for identifiers longer than the available terminal pane.
func wrapReview(s string, width int) string {
	if width < 2 {
		return wrap(s, max(1, width))
	}
	lines := []string{}
	for _, line := range strings.Split(s, "\n") {
		for lipgloss.Width(line) > width {
			cells, cut, lastSpace := 0, 0, -1
			for i, r := range line {
				if cells+runewidth.RuneWidth(r) > width {
					break
				}
				if r == ' ' && i > 0 {
					lastSpace = i
				}
				cells += runewidth.RuneWidth(r)
				cut = i + len(string(r))
			}
			if lastSpace > 0 {
				lines = append(lines, line[:lastSpace])
				line = line[lastSpace+1:]
			} else if cut > 0 {
				lines = append(lines, line[:cut])
				line = line[cut:]
			} else {
				return wrap(s, width)
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
