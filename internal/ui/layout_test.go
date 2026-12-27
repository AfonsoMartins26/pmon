package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/AfonsoMartins26/pmon/internal/proc"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Bubble Tea drops lines from the top of a view taller than the terminal. With
// a table that filled the screen, that used to hide the dialog and leave the
// user confirming a signal without seeing its target.
func TestViewAlwaysFitsTheTerminalAndShowsTheDialog(t *testing.T) {
	const width, height = 80, 24
	keys := map[string][]string{
		"":  nil,
		"/": {"Search: "},
		"k": {"Confirm SIGTERM", "PID: 1 ", "Command: process 1", "y/Enter confirms"},
		"K": {"Confirm SIGKILL", "PID: 1 ", "Command: process 1", "y/Enter confirms"},
		"r": {"Renice PID 1", "Current value: 0", "New value [-20, 19]", "Enter applies"},
	}
	for _, count := range []int{1, 200} {
		for key, wants := range keys {
			t.Run(fmt.Sprintf("%d processes, key %q", count, key), func(t *testing.T) {
				model := modelWithProcesses(count, width, height)
				if key != "" {
					updated, _ := model.Update(runeMessage(key))
					model = updated.(Model)
				}

				rendered := model.View()
				lines := strings.Split(rendered, "\n")
				if len(lines) != height {
					t.Errorf("view has %d lines, want exactly %d", len(lines), height)
				}
				for _, line := range lines {
					if got := lipgloss.Width(line); got > width {
						t.Errorf("line is %d columns wide, want at most %d: %q", got, width, line)
					}
				}
				for _, want := range wants {
					if !strings.Contains(rendered, want) {
						t.Errorf("view is missing %q:\n%s", want, rendered)
					}
				}
			})
		}
	}
}

func TestDialogShowsTheTargetInAShortTerminal(t *testing.T) {
	model := modelWithProcesses(50, 40, 6)
	updated, _ := model.Update(runeMessage("k"))
	rendered := updated.(Model).View()

	if got := len(strings.Split(rendered, "\n")); got != 6 {
		t.Errorf("view has %d lines, want 6", got)
	}
	for _, want := range []string{"Confirm SIGTERM", "PID: 1 ", "process 1"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("view is missing %q:\n%s", want, rendered)
		}
	}
}

func TestLongCommandIsShortenedInsideTheDialog(t *testing.T) {
	model := modelWithProcesses(1, 200, 24)
	model.processes[0].Command = strings.Repeat("x", 300)
	updated, _ := model.Update(runeMessage("k"))

	for _, line := range strings.Split(updated.(Model).View(), "\n") {
		if strings.Contains(line, "Command: x") {
			if !strings.Contains(line, "…") {
				t.Errorf("shortened command has no ellipsis: %q", line)
			}
			return
		}
	}
	t.Error("dialog does not show the command")
}

// The highlighted row has to stay on the process the dialog is about, even when
// the user never moved the cursor and the list reorders behind it.
func TestOpeningADialogPinsTheSelection(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 1, CPUPercent: 90},
		{PID: 2, CPUPercent: 10},
	}})
	updated, _ := model.Update(runeMessage("k"))
	model = updated.(Model)
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 1, CPUPercent: 10},
		{PID: 2, CPUPercent: 90},
	}})

	if model.selectedPID != 1 || model.dialogTarget.PID != 1 {
		t.Fatalf("selected PID %d, target PID %d; want both to stay on 1", model.selectedPID, model.dialogTarget.PID)
	}
}

func TestActionStatusClearsOnTheNextKey(t *testing.T) {
	model := modelWithProcesses(3, 80, 24)
	updated, _ := model.Update(actionResultMsg{pid: 1, err: errors.New("boom")})
	model = updated.(Model)
	if !model.statusFailed || !strings.Contains(model.View(), "boom") {
		t.Fatal("failed action is not reported")
	}

	updated, _ = model.Update(keyMessage(tea.KeyDown))
	model = updated.(Model)
	if model.statusFailed || !strings.Contains(model.View(), "3 processes") {
		t.Fatalf("status did not return to the process count:\n%s", model.View())
	}
}

func TestFooterFitsEightyColumns(t *testing.T) {
	if got := ansi.StringWidth(defaultKeyMap().footer()); got > 80 {
		t.Fatalf("footer is %d columns wide, want at most 80", got)
	}
}

func modelWithProcesses(count, width, height int) Model {
	processes := make([]proc.Process, count)
	for index := range processes {
		pid := index + 1
		processes[index] = proc.Process{
			PID:        int32(pid),
			User:       "dev",
			Command:    fmt.Sprintf("process %d", pid),
			CPUPercent: float64(count - index),
		}
	}
	model := testModel()
	model.width = width
	model.height = height
	model.applySnapshot(proc.Snapshot{Processes: processes})
	return model
}
