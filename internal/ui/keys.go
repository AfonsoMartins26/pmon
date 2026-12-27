package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
)

type keyMap struct {
	Up        key.Binding
	Down      key.Binding
	PageUp    key.Binding
	PageDown  key.Binding
	Home      key.Binding
	End       key.Binding
	Search    key.Binding
	KillTerm  key.Binding
	KillForce key.Binding
	Renice    key.Binding
	SortCPU   key.Binding
	SortMem   key.Binding
	SortPID   key.Binding
	SortName  key.Binding
	SortUser  key.Binding
	Quit      key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup/pgdn", "page"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
		),
		Home: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home/end", "start/end"),
		),
		End: key.NewBinding(
			key.WithKeys("end"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		KillTerm: key.NewBinding(
			key.WithKeys("k"),
		),
		KillForce: key.NewBinding(
			key.WithKeys("K"),
		),
		Renice: key.NewBinding(
			key.WithKeys("r"),
		),
		SortCPU: key.NewBinding(
			key.WithKeys("c"),
		),
		SortMem: key.NewBinding(
			key.WithKeys("m"),
		),
		SortPID: key.NewBinding(
			key.WithKeys("p"),
		),
		SortName: key.NewBinding(
			key.WithKeys("n"),
		),
		SortUser: key.NewBinding(
			key.WithKeys("u"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

// footer fits in 80 columns, the default width of most terminals.
func (k keyMap) footer() string {
	hint := func(keys, action string) string {
		return accentStyle.Render(keys) + mutedStyle.Render(" "+action)
	}
	return strings.Join([]string{
		hint("↑↓/j", "move"),
		hint("k", "SIGTERM") + " " + hint("K", "SIGKILL") + " " + hint("r", "renice"),
		hint("c/m/p/n/u", "sort"),
		hint("/", "search"),
		hint("q", "quit"),
	}, dimStyle.Render(" • "))
}
