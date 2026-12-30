package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/schemalens/internal/compare"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/mattn/go-runewidth"
)

var removedStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B42318", Dark: "#F28B82"}).Bold(true)

type comparisonModel struct {
	report                compare.Report
	filter                string
	cursor, width, height int
	detail                viewport.Model
}

func NewComparison(r compare.Report) tea.Model {
	m := comparisonModel{report: r, width: 90, height: 30, detail: viewport.New(50, 20)}
	m.refresh()
	return m
}

func (m comparisonModel) Init() tea.Cmd { return nil }
func (m comparisonModel) visible() []int {
	var ids []int
	for i, c := range m.report.Changes {
		if m.filter == "" || c.Kind == m.filter {
			ids = append(ids, i)
		}
	}
	return ids
}
func (m comparisonModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.refresh()
	case tea.KeyMsg:
		old, filter := m.cursor, m.filter
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(max(0, len(m.visible())-1), m.cursor+1)
		case "1":
			m.filter = ""
		case "2":
			m.filter = compare.Added
		case "3":
			m.filter = compare.Removed
		case "4":
			m.filter = compare.Changed
		case "pgup", "u":
			m.detail.HalfViewUp()
		case "pgdown", "d":
			m.detail.HalfViewDown()
		case "home":
			m.detail.GotoTop()
		case "end":
			m.detail.GotoBottom()
		}
		if filter != m.filter {
			m.cursor = 0
		}
		if old != m.cursor || filter != m.filter {
			m.refresh()
		}
	}
	return m, nil
}
func (m comparisonModel) wide() bool { return m.width >= 75 }
func (m comparisonModel) listWidth() int {
	if m.wide() {
		return min(36, max(24, m.width/3))
	}
	return max(1, m.width-2)
}
func (m comparisonModel) listHeight() int {
	if m.wide() {
		return max(1, m.height-9)
	}
	return min(4, max(1, m.height/4))
}
func (m *comparisonModel) refresh() {
	w, h := m.width-2, m.height-8
	if m.wide() {
		w = m.width - m.listWidth() - 5
		h = m.listHeight()
	} else {
		h -= m.listHeight()
	}
	m.detail.Width = max(1, w)
	m.detail.Height = max(1, h)
	ids := m.visible()
	content := "No changes in this filter."
	if len(ids) > 0 {
		c := m.report.Changes[ids[m.cursor]]
		content = changeStyle(c.Kind).Render(wrapReview(strings.ToUpper(c.Kind)+" · "+c.Object, m.detail.Width)) + "\n" + accent.Render(wrapReview(schema.OneLine(c.Table)+" · "+schema.OneLine(c.Name), m.detail.Width)) + "\n\n"
		if c.Kind != compare.Added {
			content += removedStyle.Render("Before") + "\n" + wrap(schema.SafeText(c.Before), m.detail.Width) + "\n\n"
		}
		if c.Kind != compare.Removed {
			content += keyForeign.Render("After") + "\n" + wrap(schema.SafeText(c.After), m.detail.Width)
		}
	}
	m.detail.SetContent(content)
	m.detail.GotoTop()
}
func changeStyle(kind string) lipgloss.Style {
	switch kind {
	case compare.Added:
		return keyForeign
	case compare.Removed:
		return removedStyle
	default:
		return keyPrimary
	}
}
func changeSymbol(kind string) string {
	switch kind {
	case compare.Added:
		return "+"
	case compare.Removed:
		return "−"
	default:
		return "~"
	}
}
func (m comparisonModel) list() string {
	w, h := m.listWidth(), m.listHeight()
	ids := m.visible()
	start := max(0, m.cursor-h+1)
	var lines []string
	for i := start; i < min(len(ids), start+h); i++ {
		c := m.report.Changes[ids[i]]
		line := runewidth.Truncate(changeSymbol(c.Kind)+" "+c.Object+" "+schema.OneLine(c.Table)+" · "+schema.OneLine(c.Name), w, "…")
		if i == m.cursor {
			line = selected.Width(w).Render(line)
		} else {
			line = changeStyle(c.Kind).Render(line)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, "(empty)")
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lipgloss.NewStyle().Width(w).Render(strings.Join(lines, "\n"))
}
func pane(s string, w int, focused bool) string {
	color := lipgloss.AdaptiveColor{Light: "#A1A9B3", Dark: "#465569"}
	if focused {
		color = lipgloss.AdaptiveColor{Light: "#245C9C", Dark: "#91C5F4"}
	}
	return lipgloss.NewStyle().Width(max(1, w)).Border(lipgloss.RoundedBorder()).BorderForeground(color).Render(s)
}
func (m comparisonModel) View() string {
	if m.width < 32 || m.height < 12 {
		return "SchemaLens: enlarge terminal (32×12 minimum). q to quit."
	}
	cut := func(s string) string { return runewidth.Truncate(s, m.width-1, "…") }
	header := accent.Render(cut("SCHEMALENS · COMPARISON · " + schema.OneLine(m.report.Engine)))
	label := muted.Render(cut(schema.OneLine(m.report.Before) + " → " + schema.OneLine(m.report.After)))
	summary := keyForeign.Render(fmt.Sprintf("+%d added", m.report.Added)) + "  " + removedStyle.Render(fmt.Sprintf("−%d removed", m.report.Removed)) + "  " + keyPrimary.Render(fmt.Sprintf("~%d changed", m.report.Changed))
	if m.width < 45 {
		summary = cut(compare.Summary(m.report))
	}
	filters := []string{"1 All", "2 Added", "3 Removed", "4 Changed"}
	keys := []string{"", compare.Added, compare.Removed, compare.Changed}
	if m.width < 40 {
		filters = []string{"1 All", "2 +", "3 −", "4 ~"}
	}
	for i := range filters {
		if m.filter == keys[i] {
			filters[i] = accent.Render(filters[i])
		} else {
			filters[i] = muted.Render(filters[i])
		}
	}
	body := m.list() + "\n" + m.detail.View()
	if m.wide() {
		body = lipgloss.JoinHorizontal(lipgloss.Top, pane(m.list(), m.listWidth(), false), " ", pane(m.detail.View(), m.detail.Width, true))
	}
	return strings.Join([]string{header, label, summary, strings.Join(filters, "  "), body, muted.Render(cut("↑↓ changes  1–4 filter  u/d scroll  q quit"))}, "\n")
}
