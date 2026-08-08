package ui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Home     key.Binding
	End      key.Binding
	Search   key.Binding
	SortCPU  key.Binding
	SortMem  key.Binding
	SortPID  key.Binding
	SortName key.Binding
	SortUser key.Binding
	Quit     key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "subir"),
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
	return "↑/k ↓/j pgup/pgdn home/end  •  c/m/p/n/u ordenar  •  / pesquisar  •  q sair"
}
