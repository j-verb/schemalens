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

type comparisonModel struct {
	report                compare.Report
	filter                string
	help                  bool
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
		old, filter, oldHelp := m.cursor, m.filter, m.help
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.help = !m.help
		case "esc":
			if m.help {
				m.help = false
			} else {
				m.filter = ""
			}
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = min(max(0, len(m.visible())-1), m.cursor+1)
		case "1":
			m.help = false
			m.filter = ""
		case "2":
			m.help = false
			m.filter = compare.Added
		case "3":
			m.help = false
			m.filter = compare.Removed
		case "4":
			m.help = false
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
		if old != m.cursor || filter != m.filter || oldHelp != m.help {
			m.refresh()
		}
	}
	return m, nil
}
func (m comparisonModel) compact() bool { return m.width < 45 || m.height < 18 }
func (m comparisonModel) wide() bool    { return !m.compact() && m.width >= 78 }
func (m comparisonModel) listWidth() int {
	if m.wide() {
		return min(42, max(27, m.width*36/100)) - 4
	}
	if m.compact() {
		return max(1, m.width)
	}
	return max(1, m.width-4)
}
func (m comparisonModel) listHeight() int {
	if m.wide() {
		return max(1, m.height-7)
	}
	available := m.height - 9
	if m.compact() {
		available = m.height - 7
	}
	return max(1, min(4, available/3))
}
func (m *comparisonModel) refresh() {
	w, h := m.listWidth(), max(1, m.height-9-m.listHeight())
	if m.wide() {
		w = m.width - m.listWidth() - 9
		h = m.listHeight()
	} else if m.compact() {
		h = max(1, m.height-7-m.listHeight())
	}
	m.detail.Width = max(1, w)
	m.detail.Height = max(1, h)
	if m.help {
		m.detail.SetContent(helpText(m.detail.Width, true))
		m.detail.GotoTop()
		return
	}
	ids := m.visible()
	content := "No changes in this filter."
	if len(ids) > 0 {
		c := m.report.Changes[ids[m.cursor]]
		content = changeStyle(c.Kind).Render(wrapReview(strings.ToUpper(c.Kind)+" · "+c.Object, m.detail.Width)) + "\n" + sqlInk.Render(wrapReview(schema.OneLine(c.Table)+" · "+schema.OneLine(c.Name), m.detail.Width)) + "\n\n"
		side := func(text string, width int) string {
			if c.Object == "SQL definition" {
				return codePanel(schema.SafeText(text), width)
			}
			return wrap(schema.SafeText(text), width)
		}
		if c.Kind == compare.Changed && m.detail.Width >= 62 {
			a := (m.detail.Width - 3) / 2
			b := m.detail.Width - 3 - a
			old := removedStyle.Render("Before") + "\n" + side(c.Before, a)
			new := keyForeign.Render("After") + "\n" + side(c.After, b)
			content += lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(a).Render(old), "   ", lipgloss.NewStyle().Width(b).Render(new))
		} else {
			if c.Kind != compare.Added {
				content += removedStyle.Render("Before") + "\n" + side(c.Before, m.detail.Width) + "\n\n"
			}
			if c.Kind != compare.Removed {
				content += keyForeign.Render("After") + "\n" + side(c.After, m.detail.Width)
			}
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
func (m comparisonModel) View() string {
	if m.width < 32 || m.height < 12 {
		return "SchemaLens: enlarge terminal (32×12 minimum). q to quit."
	}
	w := m.width
	header := accent.Render("SchemaLens") + "  " + sqlInk.Render(schema.OneLine(m.report.Engine)) + "  " + muted.Render("Schema comparison")
	label := muted.Render(schema.OneLine(m.report.Before) + " → " + schema.OneLine(m.report.After))
	summary := keyForeign.Render(fmt.Sprintf("+%d added", m.report.Added)) + "  " + removedStyle.Render(fmt.Sprintf("−%d removed", m.report.Removed)) + "  " + keyPrimary.Render(fmt.Sprintf("~%d changed", m.report.Changed))
	if w < 45 {
		summary = compare.Summary(m.report)
	}
	labels := []string{"1 All", "2 Added", "3 Removed", "4 Changed"}
	keys := []string{"", compare.Added, compare.Removed, compare.Changed}
	if w < 40 {
		labels = []string{"1 All", "2 +", "3 −", "4 ~"}
	}
	active := 0
	for i, k := range keys {
		if m.filter == k {
			active = i
		}
	}
	left := themePanel(positionLabel("Changes", m.cursor, len(m.visible())), m.list(), m.listWidth(), m.listHeight(), m.compact())
	title := "Before / after"
	if m.help {
		title = "Keyboard shortcuts"
	}
	right := themePanel(title, m.detail.View(), m.detail.Width, m.detail.Height, m.compact())
	body := left + "\n" + right
	if m.wide() {
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}
	footer := "↑↓ changes · 1–4 filter · u/d scroll · ? help · q quit"
	if m.help {
		footer = "Esc / ? close shortcuts · u/d scroll · q quit"
	}
	return strings.Join([]string{fitLine(header, w), fitLine(label, w), fitLine(summary, w), fitLine(themeTabs(labels, active, w), w), body, fitLine(muted.Render(footer), w)}, "\n")
}
