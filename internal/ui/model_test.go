package ui

import (
	"strings"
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

func TestSortKeysChangeColumnAndToggleDirectionImmediately(t *testing.T) {
	processes := []proc.Process{
		{PID: 30, Name: "charlie", User: "zoe", CPUPercent: 3, MemPercent: 2},
		{PID: 10, Name: "alpha", User: "maria", CPUPercent: 1, MemPercent: 3},
		{PID: 20, Name: "bravo", User: "ana", CPUPercent: 2, MemPercent: 1},
	}
	tests := []struct {
		name       string
		key        rune
		wantKey    view.SortKey
		wantDesc   bool
		wantFirst  int32
		wantToggle int32
	}{
		{name: "CPU", key: 'c', wantKey: view.SortCPU, wantDesc: true, wantFirst: 30, wantToggle: 10},
		{name: "memory", key: 'm', wantKey: view.SortMem, wantDesc: true, wantFirst: 10, wantToggle: 20},
		{name: "PID", key: 'p', wantKey: view.SortPID, wantFirst: 10, wantToggle: 30},
		{name: "name", key: 'n', wantKey: view.SortName, wantFirst: 10, wantToggle: 30},
		{name: "user", key: 'u', wantKey: view.SortUser, wantFirst: 20, wantToggle: 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := testModel()
			model.options.Key = view.SortCPU
			model.options.Descending = true
			if tt.wantKey == view.SortCPU {
				model.options.Key = view.SortPID
				model.options.Descending = false
			}
			model.applySnapshot(proc.Snapshot{Processes: processes})

			updated, _ := model.Update(runeMessage(string(tt.key)))
			model = updated.(Model)
			if model.options.Key != tt.wantKey || model.options.Descending != tt.wantDesc {
				t.Fatalf("sort = (%v, descending %v), want (%v, descending %v)", model.options.Key, model.options.Descending, tt.wantKey, tt.wantDesc)
			}
			if model.processes[0].PID != tt.wantFirst {
				t.Fatalf("first PID = %d, want immediate reorder to %d", model.processes[0].PID, tt.wantFirst)
			}

			updated, _ = model.Update(runeMessage(string(tt.key)))
			model = updated.(Model)
			if model.options.Descending == tt.wantDesc {
				t.Fatal("pressing the active sort key did not invert direction")
			}
			if model.processes[0].PID != tt.wantToggle {
				t.Fatalf("first PID after toggle = %d, want %d", model.processes[0].PID, tt.wantToggle)
			}
		})
	}
}

func TestImmediateSortPreservesSelectedPID(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, Name: "zulu", CPUPercent: 80},
		{PID: 202, Name: "alpha", CPUPercent: 20},
	}})
	model.navigate(keyMessage(tea.KeyDown))

	updated, _ := model.Update(runeMessage("n"))
	model = updated.(Model)

	if model.selectedPID != 202 {
		t.Fatalf("selected PID = %d, want 202", model.selectedPID)
	}
	if model.cursor != 0 {
		t.Fatalf("cursor = %d, want reordered position 0", model.cursor)
	}
}

func TestSearchModeEditsFilterLiterally(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 1, Name: "cmpnujkq/ worker"},
		{PID: 2, Name: "other"},
	}})

	updated, _ := model.Update(runeMessage("/"))
	model = updated.(Model)
	if model.mode != modeSearch {
		t.Fatalf("mode = %v, want search", model.mode)
	}

	for _, literal := range []string{"c", "m", "p", "n", "u", "j", "k", "q", "/"} {
		updated, _ = model.Update(runeMessage(literal))
		model = updated.(Model)
	}
	if model.options.Filter != "cmpnujkq/" {
		t.Fatalf("filter = %q, want literal command keys %q", model.options.Filter, "cmpnujkq/")
	}
	if model.options.Key != view.SortCPU || !model.options.Descending {
		t.Fatalf("sort changed in search mode: (%v, %v)", model.options.Key, model.options.Descending)
	}
	if len(model.processes) != 1 || model.processes[0].PID != 1 {
		t.Fatalf("live filtered processes = %#v, want PID 1", model.processes)
	}

	updated, _ = model.Update(keyMessage(tea.KeyBackspace))
	model = updated.(Model)
	if model.options.Filter != "cmpnujkq" {
		t.Fatalf("filter after backspace = %q, want %q", model.options.Filter, "cmpnujkq")
	}
}

func TestSearchEnterKeepsFilterAndEscapeClearsIt(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 1, Name: "worker"},
		{PID: 2, Name: "shell"},
	}})

	updated, _ := model.Update(runeMessage("/"))
	model = updated.(Model)
	updated, _ = model.Update(runeMessage("work"))
	model = updated.(Model)
	updated, _ = model.Update(keyMessage(tea.KeyEnter))
	model = updated.(Model)
	if model.mode != modeNormal || model.options.Filter != "work" || len(model.processes) != 1 {
		t.Fatalf("Enter result: mode=%v filter=%q count=%d", model.mode, model.options.Filter, len(model.processes))
	}

	updated, _ = model.Update(runeMessage("/"))
	model = updated.(Model)
	updated, _ = model.Update(keyMessage(tea.KeyEsc))
	model = updated.(Model)
	if model.mode != modeNormal || model.options.Filter != "" || len(model.processes) != 2 {
		t.Fatalf("Esc result: mode=%v filter=%q count=%d", model.mode, model.options.Filter, len(model.processes))
	}
}

func TestSearchModeKeepsRefreshTickActive(t *testing.T) {
	model := testModel()
	model.mode = modeSearch
	model.options.Filter = "work"
	model.collecting = false

	updated, command := model.Update(tickMsg{})
	model = updated.(Model)
	if !model.collecting {
		t.Fatal("tick in search mode did not start collection")
	}
	if command == nil {
		t.Fatal("tick in search mode returned no command")
	}

	updated, _ = model.Update(collectMsg{snapshot: proc.Snapshot{Processes: []proc.Process{
		{PID: 1, Name: "worker"},
		{PID: 2, Name: "shell"},
	}}})
	model = updated.(Model)
	if model.mode != modeSearch || model.options.Filter != "work" {
		t.Fatalf("refresh left search state: mode=%v filter=%q", model.mode, model.options.Filter)
	}
	if len(model.processes) != 1 || model.processes[0].PID != 1 {
		t.Fatalf("refresh did not apply active filter: %#v", model.processes)
	}
}

func TestViewShowsSortFilterStatusSearchBarAndEmptyMessage(t *testing.T) {
	model := testModel()
	model.mode = modeSearch
	model.options = view.Options{Key: view.SortUser, Filter: "absent"}
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{{PID: 1, Name: "worker"}}})

	rendered := model.View()
	for _, want := range []string{
		"Pesquisar: absent",
		"USER ↑",
		"0 de 1 processos",
		"Nenhum processo corresponde ao filtro.",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("View() missing %q:\n%s", want, rendered)
		}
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

func runeMessage(value string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)}
}
