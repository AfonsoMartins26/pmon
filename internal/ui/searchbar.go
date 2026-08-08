package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var searchBarStyle = lipgloss.NewStyle().Bold(true)

// renderSearchBar inserts the active search prompt immediately above the table.
func renderSearchBar(base, filter string, width int) string {
	lines := strings.Split(base, "\n")
	bar := searchBarStyle.Render(ansi.Truncate("Pesquisar: "+filter+"▏", max(width, 1), ""))
	if len(lines) < 2 {
		return strings.Join(append(lines, bar), "\n")
	}

	lines = append(lines, "")
	copy(lines[2:], lines[1:])
	lines[1] = bar
	return strings.Join(lines, "\n")
}
