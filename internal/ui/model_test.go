package ui

import (
	"testing"

	"github.com/afonsopm/process-monitor-go/internal/proc"
	"github.com/afonsopm/process-monitor-go/internal/view"
	tea "github.com/charmbracelet/bubbletea"
)

func TestSelectionFollowsPIDAfterReorder(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, CPUPercent: 80},
		{PID: 202, CPUPercent: 20},
	}})
	model.navigate(keyMessage(tea.KeyDown))

	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, CPUPercent: 10},
		{PID: 202, CPUPercent: 90},
	}})

	if model.selectedPID != 202 {
		t.Fatalf("selected PID = %d, want 202", model.selectedPID)
	}
	if model.cursor != 0 {
		t.Fatalf("cursor = %d, want reordered position 0", model.cursor)
	}
}

func TestSelectionFallsBackToNearestPositionWhenProcessDisappears(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, CPUPercent: 30},
		{PID: 202, CPUPercent: 20},
		{PID: 303, CPUPercent: 10},
	}})
	model.navigate(keyMessage(tea.KeyDown))

	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, CPUPercent: 30},
		{PID: 303, CPUPercent: 10},
	}})

	if model.cursor != 1 {
		t.Fatalf("cursor = %d, want previous position 1", model.cursor)
	}
	if model.selectedPID != 303 {
		t.Fatalf("selected PID = %d, want PID 303 at fallback position", model.selectedPID)
	}
}

func TestNavigationStaysWithinBounds(t *testing.T) {
	model := testModel()
	model.height = reservedRows + 3
	processes := make([]proc.Process, 10)
	for index := range processes {
		processes[index] = proc.Process{PID: int32(index + 1), CPUPercent: float64(10 - index)}
	}
	model.applySnapshot(proc.Snapshot{Processes: processes})

	for _, message := range []tea.KeyMsg{
		keyMessage(tea.KeyUp),
		keyMessage(tea.KeyPgUp),
		keyMessage(tea.KeyHome),
	} {
		model.navigate(message)
		if model.cursor != 0 {
			t.Fatalf("cursor moved above top: got %d", model.cursor)
		}
	}

	model.navigate(keyMessage(tea.KeyEnd))
	if model.cursor != len(processes)-1 {
		t.Fatalf("end cursor = %d, want %d", model.cursor, len(processes)-1)
	}
	for _, message := range []tea.KeyMsg{
		keyMessage(tea.KeyDown),
		keyMessage(tea.KeyPgDown),
		keyMessage(tea.KeyEnd),
	} {
		model.navigate(message)
		if model.cursor != len(processes)-1 {
			t.Fatalf("cursor moved below bottom: got %d", model.cursor)
		}
	}

	model.navigate(keyMessage(tea.KeyHome))
	model.navigate(keyMessage(tea.KeyPgDown))
	if model.cursor != 3 {
		t.Fatalf("page down cursor = %d, want 3", model.cursor)
	}
	model.navigate(keyMessage(tea.KeyPgUp))
	if model.cursor != 0 {
		t.Fatalf("page up cursor = %d, want 0", model.cursor)
	}
}

func testModel() Model {
	return Model{
		options: view.Options{Key: view.SortCPU, Descending: true},
		keys:    defaultKeyMap(),
		mode:    modeNormal,
		width:   80,
		height:  24,
	}
}

func keyMessage(keyType tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: keyType}
}
