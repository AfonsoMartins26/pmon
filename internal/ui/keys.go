package ui

import "github.com/charmbracelet/bubbles/key"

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
			key.WithHelp("↑", "subir"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "descer"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup/pgdn", "página"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown"),
		),
		Home: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("home/end", "início/fim"),
		),
		End: key.NewBinding(
			key.WithKeys("end"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "pesquisar"),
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
			key.WithHelp("q", "sair"),
		),
	}
}

func (k keyMap) footer() string {
	return "↑ ↓/j navegar  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u ordenar  •  / pesquisar  •  q sair"
}
