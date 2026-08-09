package ui

import (
	"testing"

	"github.com/afonsopm/process-monitor-go/internal/proc"
	tea "github.com/charmbracelet/bubbletea"
)

// The first snapshot reports zero CPU for every process, so the process that
// happens to sort first is arbitrary. Pinning the selection to it made the view
// scroll away from the top as soon as real percentages arrived.
func TestViewStaysAtTopUntilUserMoves(t *testing.T) {
	flat := make([]proc.Process, 0, 100)
	for i := 0; i < 100; i++ {
		flat = append(flat, proc.Process{PID: int32(i + 1), Name: "p"})
	}
	busy := make([]proc.Process, 0, 100)
	for i := 0; i < 100; i++ {
		// The lowest PID becomes the least busy process.
		busy = append(busy, proc.Process{PID: int32(i + 1), Name: "p", CPUPercent: float64(i)})
	}

	var m tea.Model = testModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 14})
	m, _ = m.Update(collectMsg{snapshot: proc.Snapshot{Processes: flat}})
	m, _ = m.Update(collectMsg{snapshot: proc.Snapshot{Processes: busy}})

	model := m.(Model)
	if model.offset != 0 {
		t.Errorf("offset = %d, want 0: the user never moved, so the top must stay visible", model.offset)
	}
	if model.processes[model.cursor].CPUPercent != 99 {
		t.Errorf("selection sits on %.0f%% CPU, want the busiest process at the top",
			model.processes[model.cursor].CPUPercent)
	}
}

// Once the user has moved, the selection is theirs and must follow its process.
func TestSelectionFollowsProcessAfterUserMoves(t *testing.T) {
	first := []proc.Process{
		{PID: 1, Name: "a", CPUPercent: 90},
		{PID: 2, Name: "b", CPUPercent: 50},
		{PID: 3, Name: "c", CPUPercent: 10},
	}
	reordered := []proc.Process{
		{PID: 3, Name: "c", CPUPercent: 95},
		{PID: 1, Name: "a", CPUPercent: 40},
		{PID: 2, Name: "b", CPUPercent: 20},
	}

	var m tea.Model = testModel()
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 14})
	m, _ = m.Update(collectMsg{snapshot: proc.Snapshot{Processes: first}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // select PID 2
	m, _ = m.Update(collectMsg{snapshot: proc.Snapshot{Processes: reordered}})

	model := m.(Model)
	if model.selectedPID != 2 {
		t.Errorf("selected PID = %d, want 2 to follow the process the user picked", model.selectedPID)
	}
	if model.processes[model.cursor].PID != 2 {
		t.Errorf("cursor points at PID %d, want 2", model.processes[model.cursor].PID)
	}
}
