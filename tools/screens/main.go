// Command screens draws the README images. It drives the real interface over
// the simulated machine in internal/demo and writes what it renders as SVG:
//
//	go run ./tools/screens
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/AfonsoMartins26/pmon/internal/demo"
	"github.com/AfonsoMartins26/pmon/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func main() {
	log.SetFlags(0)
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)

	write("demo.svg", "pmon finding a runaway process, killing it, and renicing another", tour())
	write("kill.svg", "The kill dialog, showing the signal, PID, user and command", still(func(s *session) {
		s.press("k")
	}))
	write("renice.svg", "The renice dialog, showing the current nice value and the new one", still(func(s *session) {
		s.press("down")
		s.press("r")
		s.press("10")
	}))
}

// tour is the story the animated demo tells.
func tour() []frame {
	s := newSession(84, 17)

	s.caption("", "Every process, refreshed each second")
	s.refresh(3)

	s.caption("/", "Search by name, command or user")
	s.press("/")
	s.hold(0.7)
	for _, letter := range "watch" {
		s.press(string(letter))
		s.hold(0.16)
	}
	s.hold(0.8)
	s.caption("enter", "Keep the filter")
	s.press("enter")
	s.hold(0.9)

	s.caption("k", "Check the target before anything is sent")
	s.press("k")
	s.hold(2.4)
	s.caption("enter", "Confirm, and the process is gone")
	s.press("enter")
	s.refresh(1)
	s.hold(0.6)

	s.caption("esc", "Clear the filter: CPU has dropped")
	s.press("/")
	s.press("esc")
	s.refresh(3)

	s.caption("r", "Or make a process yield instead")
	s.press("r")
	s.hold(1)
	for _, digit := range "10" {
		s.press(string(digit))
		s.hold(0.3)
	}
	s.hold(0.7)
	s.caption("enter", "Apply the new priority")
	s.press("enter")
	s.refresh(2)

	s.caption("m", "Sort by any column")
	s.press("m")
	s.refresh(3)
	return s.frames
}

func still(act func(*session)) []frame {
	s := newSession(62, 13)
	s.refresh(10)
	act(s)
	s.frames = nil
	s.hold(1)
	return s.frames
}

// session drives the interface the way Bubble Tea would, minus the terminal.
type session struct {
	model  tea.Model
	width  int
	key    string
	text   string
	frames []frame
}

func newSession(width, height int) *session {
	machine := demo.New()
	s := &session{model: ui.NewModel(context.Background(), machine, machine), width: width}
	s.send(tea.WindowSizeMsg{Width: width, Height: height})
	return s
}

func (s *session) send(msg tea.Msg) {
	model, command := s.model.Update(msg)
	s.model = model
	if command != nil {
		s.model, _ = s.model.Update(command())
	}
}

func (s *session) press(key string) {
	switch key {
	case "enter":
		s.send(tea.KeyMsg{Type: tea.KeyEnter})
	case "esc":
		s.send(tea.KeyMsg{Type: tea.KeyEsc})
	case "down":
		s.send(tea.KeyMsg{Type: tea.KeyDown})
	default:
		s.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	}
}

// refresh collects count snapshots, one second apart. Init batches the first
// collection with the refresh timer; only the collection is wanted here.
func (s *session) refresh(count int) {
	for range count {
		collect := s.model.Init()().(tea.BatchMsg)[0]
		s.send(collect())
		s.hold(1)
	}
}

func (s *session) caption(key, text string) {
	s.key, s.text = key, text
}

func (s *session) hold(seconds float64) {
	s.frames = append(s.frames, frame{
		rows:    parse(s.model.View(), s.width),
		key:     s.key,
		caption: s.text,
		seconds: seconds,
	})
}

func write(name, title string, frames []frame) {
	path := filepath.Join("docs", name)
	if err := os.WriteFile(path, []byte(render(title, frames)), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", path)
}
