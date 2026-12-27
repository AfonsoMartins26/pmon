package ui

import "github.com/charmbracelet/lipgloss"

// Colors adapt to light and dark terminals. Every one of them repeats
// something the text already says, so nothing is lost without color.
var (
	accentColor  = lipgloss.AdaptiveColor{Light: "#0F766E", Dark: "#4FD1C5"}
	dangerColor  = lipgloss.AdaptiveColor{Light: "#B42318", Dark: "#F2705E"}
	warningColor = lipgloss.AdaptiveColor{Light: "#8A5A00", Dark: "#E8B45A"}
	mutedColor   = lipgloss.AdaptiveColor{Light: "#5F6770", Dark: "#9AA1AA"}
	dimColor     = lipgloss.AdaptiveColor{Light: "#A3A9B0", Dark: "#565D66"}
	onAccent     = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#04211F"}

	plainStyle   = lipgloss.NewStyle()
	boldStyle    = lipgloss.NewStyle().Bold(true)
	accentStyle  = lipgloss.NewStyle().Foreground(accentColor)
	dangerStyle  = lipgloss.NewStyle().Foreground(dangerColor)
	warningStyle = lipgloss.NewStyle().Foreground(warningColor)
	mutedStyle   = lipgloss.NewStyle().Foreground(mutedColor)
	dimStyle     = lipgloss.NewStyle().Foreground(dimColor)

	selectedRowStyle = lipgloss.NewStyle().Bold(true).Foreground(onAccent).Background(accentColor)
)

const (
	warmLoad = 40
	hotLoad  = 80
)

// loadStyle colors a CPU percentage by how much of a core, or of the whole
// machine, it takes.
func loadStyle(percent float64) lipgloss.Style {
	switch {
	case percent >= hotLoad:
		return dangerStyle
	case percent >= warmLoad:
		return warningStyle
	default:
		return plainStyle
	}
}
