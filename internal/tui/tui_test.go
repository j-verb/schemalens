package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/schemalens/internal/compare"
	"github.com/j-verb/schemalens/internal/schema"
)

func TestNavigation(t *testing.T) {
	d, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m := New(d)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if !strings.Contains(m.View(), "customers") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
	if !strings.Contains(m.View(), "order_items") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.WindowSizeMsg{Width: 45, Height: 20})
	if !strings.Contains(m.View(), "order_items") {
		t.Fatal(m.View())
	}
}

func TestEmpty(t *testing.T) {
	m := New(schema.Database{})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if !strings.Contains(m.View(), "No user tables") {
		t.Fatal(m.View())
	}
}

func TestArchitectureNavigationAndWidths(t *testing.T) {
	d, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var m tea.Model = New(d)
	key := func(s string) { m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	m, _ = m.Update(tea.WindowSizeMsg{Width: 110, Height: 35})
	key("5")
	if !strings.Contains(m.View(), "link 1/1") || !strings.Contains(m.View(), "orders") || !strings.Contains(m.View(), "customer_id") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.(model).db.Tables[m.(model).cursor].Name != "orders" {
		t.Fatal("Enter did not navigate")
	}
	if !strings.Contains(m.View(), "link 1/2") {
		t.Fatal(m.View())
	}
	key("n")
	if !strings.Contains(m.View(), "link 2/2") {
		t.Fatal(m.View())
	}
	key("p")
	if !strings.Contains(m.View(), "link 1/2") {
		t.Fatal(m.View())
	}
	for _, w := range []int{32, 45, 60, 80, 110} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		for _, line := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(line) > w {
				t.Fatalf("width %d overflow %d: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

func TestAnalysisScopeAndWidths(t *testing.T) {
	d, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m := New(d)
	key := func(s string) { m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	m, _ = m.Update(tea.WindowSizeMsg{Width: 110, Height: 35})
	key("6")
	if !strings.Contains(m.View(), "Analysis · customers") || !strings.Contains(m.View(), "No findings") {
		t.Fatal(m.View())
	}
	key("a")
	if !strings.Contains(m.View(), "Analysis · All objects") || !strings.Contains(m.View(), "Foreign-key index candidate") {
		t.Fatal(m.View())
	}
	for _, w := range []int{32, 45, 52, 65, 80, 110} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		for _, line := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(line) > w {
				t.Fatalf("width %d overflow: %q", w, line)
			}
		}
	}
	key("a")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if !strings.Contains(m.View(), "order_items") || !strings.Contains(m.View(), "Foreign-key index candidate") {
		t.Fatal(m.View())
	}
}

func TestObjectSearch(t *testing.T) {
	d, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m := New(d)
	key := func(s string) { m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	key("/")
	key("ord")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "Filter: ord") || len(m.(model).visible()) != 3 {
		t.Fatal(m.View())
	}
	key("/")
	key("zzzz")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(m.View(), "No matching objects") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.(model).visible()) != 5 {
		t.Fatal(m.View())
	}
}

func TestComparisonView(t *testing.T) {
	a, b, err := compare.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r, err := compare.Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	m := NewComparison(r)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	if len(m.(comparisonModel).visible()) != 2 || !strings.Contains(m.View(), "REMOVED") {
		t.Fatal(m.View())
	}
	for _, w := range []int{32, 45, 60, 80, 110} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: 25})
		for _, line := range strings.Split(m.View(), "\n") {
			if lipgloss.Width(line) > w {
				t.Fatalf("width %d overflow %d: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

func TestThemeGeometryAndHelp(t *testing.T) {
	d, err := schema.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	m := New(d)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if !strings.Contains(m.View(), "Keyboard shortcuts") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if strings.Contains(m.View(), "Keyboard shortcuts") {
		t.Fatal(m.View())
	}
	for _, size := range [][2]int{{32, 12}, {45, 18}, {52, 20}, {77, 25}, {78, 18}, {110, 30}, {150, 40}} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, tab := range []string{"1", "2", "3", "4", "5", "6"} {
			m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tab)})
			lines := strings.Split(m.View(), "\n")
			if len(lines) > size[1] {
				t.Fatalf("%v tab %s height overflow: %d", size, tab, len(lines))
			}
			for _, line := range lines {
				if lipgloss.Width(line) > size[0] {
					t.Fatalf("%v tab %s width overflow: %d %q", size, tab, lipgloss.Width(line), line)
				}
			}
		}
	}
}

func TestComparisonSideBySideAndHelp(t *testing.T) {
	a, b, err := compare.Demo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r, err := compare.Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	m := NewComparison(r)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 130, Height: 30})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("4")})
	aligned := false
	for _, line := range strings.Split(m.View(), "\n") {
		if strings.Contains(line, "Before") && strings.Contains(line, "After") {
			aligned = true
		}
	}
	if !aligned {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	if !strings.Contains(m.View(), "Keyboard shortcuts") {
		t.Fatal(m.View())
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	for _, size := range [][2]int{{32, 12}, {45, 18}, {60, 25}, {78, 18}, {130, 30}} {
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(m.View(), "\n")
		if len(lines) > size[1] {
			t.Fatalf("%v height overflow: %d", size, len(lines))
		}
		for _, line := range lines {
			if lipgloss.Width(line) > size[0] {
				t.Fatalf("%v width overflow: %d %q", size, lipgloss.Width(line), line)
			}
		}
	}
}
