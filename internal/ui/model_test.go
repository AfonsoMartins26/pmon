package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/afonsopm/process-monitor-go/internal/actions"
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

func TestKillKeysOpenConfirmationWithoutCallingController(t *testing.T) {
	tests := []struct {
		key        string
		wantSignal actions.Signal
	}{
		{key: "k", wantSignal: actions.SIGTERM},
		{key: "K", wantSignal: actions.SIGKILL},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			controller := &fakeController{}
			model := actionTestModel(controller)

			updated, command := model.Update(runeMessage(tt.key))
			model = updated.(Model)

			if model.mode != modeKill || model.dialogSignal != tt.wantSignal {
				t.Fatalf("dialog = (mode %v, signal %v), want kill/%v", model.mode, model.dialogSignal, tt.wantSignal)
			}
			if model.dialogTarget.PID != 202 {
				t.Fatalf("target PID = %d, want 202", model.dialogTarget.PID)
			}
			if command != nil || len(controller.signalCalls) != 0 {
				t.Fatal("opening kill dialog called the controller")
			}
		})
	}
}

func TestKillCancellationNeverCallsController(t *testing.T) {
	cancellations := []tea.KeyMsg{
		keyMessage(tea.KeyEsc),
		runeMessage("n"),
		runeMessage("x"),
	}
	for _, cancellation := range cancellations {
		controller := &fakeController{}
		model := actionTestModel(controller)
		updated, _ := model.Update(runeMessage("k"))
		model = updated.(Model)

		updated, command := model.Update(cancellation)
		model = updated.(Model)
		if model.mode != modeNormal || command != nil || len(controller.signalCalls) != 0 {
			t.Fatalf("cancellation %v sent a signal or left dialog open", cancellation)
		}
	}
}

func TestKillConfirmationCallsControllerWithCorrectSignalAndPID(t *testing.T) {
	tests := []struct {
		name       string
		open       string
		confirm    tea.KeyMsg
		wantSignal actions.Signal
	}{
		{name: "SIGTERM with s", open: "k", confirm: runeMessage("s"), wantSignal: actions.SIGTERM},
		{name: "SIGKILL with y", open: "K", confirm: runeMessage("y"), wantSignal: actions.SIGKILL},
		{name: "SIGTERM with enter", open: "k", confirm: keyMessage(tea.KeyEnter), wantSignal: actions.SIGTERM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := &fakeController{}
			model := actionTestModel(controller)
			updated, _ := model.Update(runeMessage(tt.open))
			model = updated.(Model)

			updated, command := model.Update(tt.confirm)
			model = updated.(Model)
			if model.mode != modeNormal || command == nil {
				t.Fatal("confirmation did not close dialog and return a command")
			}
			if len(controller.signalCalls) != 0 {
				t.Fatal("controller was called synchronously from Update")
			}
			message := command()
			if len(controller.signalCalls) != 1 {
				t.Fatalf("signal calls = %d, want 1", len(controller.signalCalls))
			}
			call := controller.signalCalls[0]
			if call.pid != 202 || call.signal != tt.wantSignal {
				t.Fatalf("signal call = (%d, %v), want (202, %v)", call.pid, call.signal, tt.wantSignal)
			}
			if _, ok := message.(actionResultMsg); !ok {
				t.Fatalf("command result = %T, want actionResultMsg", message)
			}
		})
	}
}

func TestKillDialogKeepsOriginalPIDAcrossReorder(t *testing.T) {
	controller := &fakeController{}
	model := actionTestModel(controller)
	updated, _ := model.Update(runeMessage("k"))
	model = updated.(Model)

	model.options.Key = view.SortName
	model.options.Descending = true
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, Name: "alpha"},
		{PID: 202, Name: "zulu"},
	}})
	if model.cursor != 0 || model.dialogTarget.PID != 202 {
		t.Fatalf("reorder result = cursor %d, captured PID %d; want cursor 0 and PID 202", model.cursor, model.dialogTarget.PID)
	}

	updated, command := model.Update(keyMessage(tea.KeyEnter))
	model = updated.(Model)
	command()
	if len(controller.signalCalls) != 1 || controller.signalCalls[0].pid != 202 {
		t.Fatalf("signal calls = %#v, want captured PID 202", controller.signalCalls)
	}
}

func TestReniceValidationAndAsyncControllerCall(t *testing.T) {
	valid := []struct {
		input string
		want  int
	}{
		{input: "-20", want: -20},
		{input: "19", want: 19},
		{input: "-5", want: -5},
	}
	for _, tt := range valid {
		t.Run("valid "+tt.input, func(t *testing.T) {
			controller := &fakeController{}
			model := actionTestModel(controller)
			updated, _ := model.Update(runeMessage("r"))
			model = updated.(Model)
			updated, _ = model.Update(runeMessage(tt.input))
			model = updated.(Model)
			updated, command := model.Update(keyMessage(tea.KeyEnter))
			model = updated.(Model)

			if command == nil || model.mode != modeNormal {
				t.Fatal("valid nice did not produce a command and close the dialog")
			}
			if len(controller.reniceCalls) != 0 {
				t.Fatal("controller was called synchronously from Update")
			}
			command()
			if len(controller.reniceCalls) != 1 || controller.reniceCalls[0].pid != 202 || controller.reniceCalls[0].nice != tt.want {
				t.Fatalf("renice calls = %#v, want PID 202 nice %d", controller.reniceCalls, tt.want)
			}
		})
	}

	for _, input := range []string{"-21", "20", "abc"} {
		t.Run("invalid "+input, func(t *testing.T) {
			controller := &fakeController{}
			model := actionTestModel(controller)
			updated, _ := model.Update(runeMessage("r"))
			model = updated.(Model)
			updated, _ = model.Update(runeMessage(input))
			model = updated.(Model)
			updated, command := model.Update(keyMessage(tea.KeyEnter))
			model = updated.(Model)

			if command != nil || model.mode != modeRenice || model.dialogError == "" {
				t.Fatalf("invalid nice %q did not remain in dialog with an error", input)
			}
			if len(controller.reniceCalls) != 0 {
				t.Fatal("invalid nice called the controller")
			}
			if !strings.Contains(model.View(), model.dialogError) {
				t.Fatal("validation error is not rendered inside the dialog")
			}
		})
	}
}

func TestReniceEscapeCancelsWithoutControllerCall(t *testing.T) {
	controller := &fakeController{}
	model := actionTestModel(controller)
	updated, _ := model.Update(runeMessage("r"))
	model = updated.(Model)
	updated, _ = model.Update(runeMessage("-5"))
	model = updated.(Model)
	updated, command := model.Update(keyMessage(tea.KeyEsc))
	model = updated.(Model)

	if model.mode != modeNormal || command != nil || len(controller.reniceCalls) != 0 {
		t.Fatal("Esc did not cancel renice cleanly")
	}
}

func TestDialogsCaptureCommandsAndKeepRefreshActive(t *testing.T) {
	controller := &fakeController{}
	model := actionTestModel(controller)
	updated, _ := model.Update(runeMessage("r"))
	model = updated.(Model)
	originalCursor := model.cursor
	originalSort := model.options.Key

	for _, input := range []tea.KeyMsg{runeMessage("j"), runeMessage("c"), runeMessage("/"), keyMessage(tea.KeyUp)} {
		updated, _ = model.Update(input)
		model = updated.(Model)
	}
	if model.cursor != originalCursor || model.options.Key != originalSort || model.mode != modeRenice {
		t.Fatal("dialog allowed a normal navigation, sort, or search command")
	}

	model.collecting = false
	updated, command := model.Update(tickMsg{})
	model = updated.(Model)
	if !model.collecting || command == nil || model.mode != modeRenice {
		t.Fatal("refresh tick did not remain active under dialog")
	}
}

func TestActionSentinelErrorsProducePortugueseStatus(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "not permitted",
			err:  errors.Join(errors.New("system call failed"), actions.ErrNotPermitted),
			want: "Sem permissão: pode ser necessário usar sudo/privilégios para atuar sobre processos de outros utilizadores.",
		},
		{
			name: "no such process",
			err:  errors.Join(errors.New("system call failed"), actions.ErrNoSuchProcess),
			want: "O processo já não existe (provavelmente terminou entretanto).",
		},
		{
			name: "invalid nice",
			err:  errors.Join(errors.New("system call failed"), actions.ErrInvalidNice),
			want: "Valor de nice inválido: está fora do intervalo permitido [-20, 19].",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := &fakeController{reniceErr: tt.err}
			model := actionTestModel(controller)
			model.width = 200
			updated, _ := model.Update(runeMessage("r"))
			model = updated.(Model)
			updated, _ = model.Update(runeMessage("-5"))
			model = updated.(Model)
			updated, command := model.Update(keyMessage(tea.KeyEnter))
			model = updated.(Model)
			if command == nil || len(controller.reniceCalls) != 0 {
				t.Fatal("renice error path did not defer the controller call to a command")
			}
			updated, _ = model.Update(command())
			model = updated.(Model)
			if model.status != tt.want {
				t.Fatalf("status = %q, want %q", model.status, tt.want)
			}
			if !strings.Contains(model.View(), tt.want) {
				t.Fatal("status message is not rendered in the status bar")
			}
		})
	}
}

func TestActionDialogsRenderCapturedProcessDetailsAndFooter(t *testing.T) {
	model := actionTestModel(&fakeController{})
	updated, _ := model.Update(runeMessage("K"))
	model = updated.(Model)
	for _, want := range []string{"SIGKILL", "PID: 202", "Utilizador: bob", "Comando: sleep 100", "k SIGTERM K SIGKILL r renice"} {
		if !strings.Contains(model.View(), want) {
			t.Fatalf("kill dialog/footer missing %q", want)
		}
	}

	model.closeDialog()
	updated, _ = model.Update(runeMessage("r"))
	model = updated.(Model)
	for _, want := range []string{"Alterar nice do PID 202", "Valor atual: 7", "Novo valor [-20, 19]"} {
		if !strings.Contains(model.View(), want) {
			t.Fatalf("renice dialog missing %q", want)
		}
	}
}

type signalCall struct {
	pid    int32
	signal actions.Signal
}

type reniceCall struct {
	pid  int32
	nice int
}

type fakeController struct {
	signalErr   error
	reniceErr   error
	signalCalls []signalCall
	reniceCalls []reniceCall
}

func (f *fakeController) Signal(pid int32, signal actions.Signal) error {
	f.signalCalls = append(f.signalCalls, signalCall{pid: pid, signal: signal})
	return f.signalErr
}

func (f *fakeController) Renice(pid int32, nice int) error {
	f.reniceCalls = append(f.reniceCalls, reniceCall{pid: pid, nice: nice})
	return f.reniceErr
}

func actionTestModel(controller actions.Controller) Model {
	model := testModel()
	model.controller = controller
	model.applySnapshot(proc.Snapshot{Processes: []proc.Process{
		{PID: 101, User: "alice", Name: "alpha", Command: "alpha --serve", CPUPercent: 80, Nice: 0},
		{PID: 202, User: "bob", Name: "sleep", Command: "sleep 100", CPUPercent: 20, Nice: 7},
	}})
	model.navigate(keyMessage(tea.KeyDown))
	return model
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
