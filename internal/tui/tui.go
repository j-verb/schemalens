// Package tui renders the database catalog without executing user SQL.
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/schemalens/internal/analysis"
	"github.com/j-verb/schemalens/internal/architecture"
	"github.com/j-verb/schemalens/internal/schema"
	"github.com/mattn/go-runewidth"
)

var (
	accent   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#245C9C", Dark: "#91C5F4"}).Bold(true)
	muted    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#525B66", Dark: "#A0AAB8"})
	selected = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#285A86")).Bold(true)
)

type model struct {
	db                         schema.Database
	graph                      architecture.Graph
	review                     analysis.Report
	allFindings                bool
	query                      string
	searching                  bool
	edge                       int
	cursor, tab, width, height int
	detail                     viewport.Model
}

func New(db schema.Database) tea.Model {
	m := model{db: db, graph: architecture.Build(db), review: analysis.Inspect(db), width: 80, height: 24, detail: viewport.New(56, 15)}
	m.refresh(true)
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.refresh(false)
	case tea.KeyMsg:
		if m.searching && msg.String() != "ctrl+c" {
			switch msg.String() {
			case "enter":
				m.searching = false
			case "esc":
				m.searching = false
				m.query = ""
			case "backspace":
				r := []rune(m.query)
				if len(r) > 0 {
					m.query = string(r[:len(r)-1])
				}
			case "ctrl+u":
				m.query = ""
			default:
				if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
					m.query += string(msg.Runes)
					if msg.Type == tea.KeySpace && len(msg.Runes) == 0 {
						m.query += " "
					}
				}
			}
			m.syncCursor()
			m.edge = 0
			m.refresh(true)
			return m, nil
		}
		oldCursor, oldTab, oldEdge, oldScope, oldQuery := m.cursor, m.tab, m.edge, m.allFindings, m.query
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "/":
			m.searching = true
			return m, nil
		case "esc":
			m.query = ""
			m.syncCursor()
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % 6
		case "shift+tab", "left", "h":
			m.tab = (m.tab + 5) % 6
		case "1", "2", "3", "4", "5", "6":
			m.tab = int(msg.String()[0] - '1')
		case "n", "p", "enter":
			if m.tab == 4 && m.cursor >= 0 && m.cursor < len(m.db.Tables) {
				links := m.graph.Adjacent(m.cursor)
				if len(links) > 0 {
					switch msg.String() {
					case "n":
						m.edge = (m.edge + 1) % len(links)
					case "p":
						m.edge = (m.edge + len(links) - 1) % len(links)
					case "enter":
						other := m.graph.Nodes[m.graph.Edges[links[m.edge]].Other(m.cursor)]
						if other.TableIndex >= 0 {
							m.cursor = other.TableIndex
							if !m.matches(m.cursor) {
								m.query = ""
							}
						}
					}
				}
			}
		case "a":
			if m.tab == 5 {
				m.allFindings = !m.allFindings
			}
		case "pgup", "u":
			m.detail.HalfViewUp()
		case "pgdown", "d":
			m.detail.HalfViewDown()
		case "home":
			m.detail.GotoTop()
		case "end":
			m.detail.GotoBottom()
		}
		if oldCursor != m.cursor || oldTab != m.tab {
			m.edge = 0
		}
		if oldCursor != m.cursor || oldTab != m.tab || oldEdge != m.edge || oldScope != m.allFindings || oldQuery != m.query {
			m.refresh(true)
		}
	}
	return m, nil
}

func (m model) matches(i int) bool {
	return m.query == "" || strings.Contains(strings.ToLower(m.db.Tables[i].Name), strings.ToLower(m.query))
}
func (m model) visible() []int {
	var ids []int
	for i := range m.db.Tables {
		if m.matches(i) {
			ids = append(ids, i)
		}
	}
	return ids
}
func (m *model) syncCursor() {
	ids := m.visible()
	if len(ids) == 0 {
		m.cursor = -1
		return
	}
	for _, i := range ids {
		if i == m.cursor {
			return
		}
	}
	m.cursor = ids[0]
}
func (m *model) move(delta int) {
	ids := m.visible()
	if len(ids) == 0 {
		return
	}
	for i, id := range ids {
		if id == m.cursor {
			m.cursor = ids[max(0, min(len(ids)-1, i+delta))]
			return
		}
	}
	m.cursor = ids[0]
}
func (m model) narrow() bool   { return m.width < 70 }
func (m model) listWidth() int { return min(29, max(20, m.width/3)) }
func (m model) listHeight() int {
	if m.narrow() {
		return min(5, max(1, m.height/4))
	}
	return max(1, m.height-9)
}

func (m *model) refresh(reset bool) {
	w := m.width - 2
	h := m.height - 8
	if m.narrow() {
		h -= m.listHeight() + 1
	} else {
		w = m.width - m.listWidth() - 5
		h = m.listHeight()
	}
	m.detail.Width = max(1, w)
	m.detail.Height = max(1, h)
	if m.cursor < 0 && !(m.tab == 5 && m.allFindings) {
		m.detail.SetContent(wrapReview("No matching objects. Press Esc to clear search.", m.detail.Width))
		if reset {
			m.detail.GotoTop()
		}
		return
	}
	if m.tab == 5 {
		m.detail.SetContent(m.analysisView(m.detail.Width))
		if reset {
			m.detail.GotoTop()
		}
		return
	}
	if m.tab == 4 && len(m.db.Tables) > 0 && m.detail.Width >= 12 {
		m.detail.SetContent(m.architectureView(m.detail.Width))
		if reset {
			m.detail.GotoTop()
		}
		return
	}
	content := "No user tables or views found."
	if len(m.db.Tables) > 0 {
		t := m.db.Tables[m.cursor]
		switch m.tab {
		case 0:
			content = columnTable(t, m.detail.Width)
		case 1:
			content = schema.Relationships(m.db, t.Name)
		case 2:
			content = schema.Indexes(t)
		case 3:
			content = schema.SafeText(t.DDL)
		}
		content = fmt.Sprintf("%s\n\n%s", wrapReview(schema.OneLine(t.Name)+" ["+t.Kind+"]", m.detail.Width), content)
	}
	if m.tab == 0 {
		m.detail.SetContent(content)
	} else if m.tab == 3 {
		m.detail.SetContent(wrap(content, m.detail.Width))
	} else {
		m.detail.SetContent(wrapReview(content, m.detail.Width))
	}
	if reset {
		m.detail.GotoTop()
	}
}

// Hard wrap by terminal cell width; no content is silently clipped horizontally.
func wrap(s string, width int) string {
	var b strings.Builder
	for i, line := range strings.Split(strings.ReplaceAll(s, "\t", "    "), "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		n := 0
		for _, r := range line {
			rw := runewidth.RuneWidth(r)
			if n > 0 && n+rw > width {
				b.WriteByte('\n')
				n = 0
			}
			b.WriteRune(r)
			n += rw
		}
	}
	return b.String()
}

func (m model) list() string {
	width := m.listWidth()
	if m.narrow() {
		width = max(1, m.width-2)
	}
	h := m.listHeight()
	ids := m.visible()
	pos := 0
	for i, id := range ids {
		if id == m.cursor {
			pos = i
		}
	}
	start := max(0, pos-h+1)
	end := min(len(ids), start+h)
	lines := make([]string, 0, h)
	for _, i := range ids[start:end] {
		t := m.db.Tables[i]
		prefix := "  "
		if i == m.cursor {
			prefix = "› "
		}
		kind := "T"
		if t.Kind == "view" || t.Kind == "materialized view" {
			kind = "V"
		}
		if t.Kind == "virtual" {
			kind = "*"
		}
		line := runewidth.Truncate(prefix+kind+" "+schema.OneLine(t.Name), width, "…")
		if i == m.cursor {
			line = selected.Width(width).Render(line)
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, muted.Render("(empty)"))
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	return lipgloss.NewStyle().Width(width).Render(strings.Join(lines, "\n"))
}

func (m model) View() string {
	if m.width < 32 || m.height < 12 {
		return "SchemaLens: enlarge terminal (32×12 minimum). q to quit."
	}
	cut := func(s string) string { return runewidth.Truncate(s, m.width-1, "…") }
	header := accent.Render(cut("SCHEMALENS  ·  " + schema.OneLine(m.db.Engine) + "  ·  " + schema.OneLine(m.db.Name) + "  ·  READ ONLY"))
	summary := muted.Render(cut(schema.Summary(m.db)))
	names := []string{"1 Columns", "2 Relations", "3 Indexes", "4 SQL", "5 Architecture", "6 Analysis"}
	if m.width < 73 {
		names = []string{"1 Cols", "2 Rels", "3 Idx", "4 SQL", "5 Arch", "6 Analyze"}
	}
	if m.width < 51 {
		names = []string{"1 C", "2 R", "3 I", "4 Q", "5 A", "6 R"}
	}
	for i := range names {
		if i == m.tab {
			names[i] = accent.Render(names[i])
		} else {
			names[i] = muted.Render(names[i])
		}
	}
	tabs := strings.Join(names, "  ")
	body := m.detail.View()
	if m.narrow() {
		body = m.list() + "\n" + body
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top, pane(m.list(), m.listWidth(), false), " ", pane(body, m.detail.Width, true))
	}
	footerText := fmt.Sprintf("↑↓ tables  Tab sections  u/d scroll  q quit  ·  %d%%", int(m.detail.ScrollPercent()*100))
	if m.tab == 4 {
		footerText = "n/p links  Enter open  ↑↓ tables  u/d scroll  q quit"
	}
	if m.tab == 5 {
		footerText = "a scope  ↑↓ tables  u/d scroll  Tab sections  q quit"
	}
	footer := muted.Render(cut(footerText))
	search := fmt.Sprintf("Objects %d/%d · / search", len(m.visible()), len(m.db.Tables))
	if m.searching {
		search = "Search: " + schema.OneLine(m.query) + "▏ · Enter apply · Esc clear"
	} else if m.query != "" {
		search = fmt.Sprintf("Filter: %s · %d/%d · Esc clear", schema.OneLine(m.query), len(m.visible()), len(m.db.Tables))
	}
	return strings.Join([]string{header, summary, tabs, muted.Render(cut(search)), body, footer}, "\n")
}
