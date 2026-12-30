package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
