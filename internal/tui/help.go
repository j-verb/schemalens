package tui

import "strings"

func helpText(width int, comparison bool) string {
	lines := []string{"Navigation", "↑ / ↓, j / k    Select object", "u / d, PgUp / PgDn    Scroll details", "Home / End    Top or bottom"}
	if comparison {
		lines[1] = "↑ / ↓, j / k    Select change"
		lines = append(lines, "", "Filters", "1 All  ·  2 Added  ·  3 Removed  ·  4 Changed")
	} else {
		lines = append(lines, "", "Explorer", "Tab / Shift-Tab    Switch sections", "1–6    Open section", "/    Search by object name", "Enter    Keep filter", "Esc    Clear filter", "", "Architecture", "n / p    Next / previous link", "Enter    Open related table", "", "Analysis", "a    Toggle all / selected table")
	}
	lines = append(lines, "", "? / Esc    Close help", "q / Ctrl+C    Quit")
	return wrapReview(strings.Join(lines, "\n"), width)
}
