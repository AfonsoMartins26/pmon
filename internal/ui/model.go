// Package ui implements the interactive Bubble Tea process table.
package ui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/afonsopm/process-monitor-go/internal/actions"
	"github.com/afonsopm/process-monitor-go/internal/proc"
	"github.com/afonsopm/process-monitor-go/internal/sparkline"
	"github.com/afonsopm/process-monitor-go/internal/view"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	refreshInterval = time.Second
	reservedRows    = 4 // global header, table header, status and key footer
	historyCapacity = 60
	sparklineWidth  = 10
)

type mode int

const (
	modeNormal mode = iota
	modeSearch
	modeKill
	modeRenice
)

type tickMsg time.Time

type collectMsg struct {
	snapshot proc.Snapshot
	err      error
}

type actionKind int

const (
	actionSignal actionKind = iota
	actionRenice
)

type actionResultMsg struct {
	kind   actionKind
	pid    int32
	signal actions.Signal
	nice   int
	err    error
}

// Model is the complete process-monitor UI state.
type Model struct {
	ctx        context.Context
	collector  proc.Collector
	controller actions.Controller
	options    view.Options
	keys       keyMap
	mode       mode

	snapshot    proc.Snapshot
	cpuHistory  sparkline.Buffer
	memHistory  sparkline.Buffer
	processes   []proc.Process
	selectedPID int32
	cursor      int
	offset      int
	width       int
	height      int
	statusErr   error
	// selectionPinned records that the user moved the cursor at least once.
	selectionPinned bool
	status          string
	collecting      bool

	dialogTarget proc.Process
	dialogSignal actions.Signal
	niceInput    string
	dialogError  string
}

// NewModel creates a model ready to collect its first snapshot immediately.
func NewModel(ctx context.Context, collector proc.Collector, controller actions.Controller) Model {
	return Model{
		ctx:        ctx,
		collector:  collector,
		controller: controller,
		options: view.Options{
			Key:        view.SortCPU,
			Descending: true,
		},
		keys:       defaultKeyMap(),
		mode:       modeNormal,
		width:      80,
		height:     24,
		collecting: true,
		cpuHistory: sparkline.New(historyCapacity),
		memHistory: sparkline.New(historyCapacity),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.collectCmd(), tickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.mode {
		case modeSearch:
			return m.updateSearch(msg)
		case modeKill:
			return m.updateKill(msg)
		case modeRenice:
			return m.updateRenice(msg)
		}
		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.Search) {
			m.mode = modeSearch
			m.ensureSelectionVisible()
			return m, nil
		}
		if key.Matches(msg, m.keys.KillTerm) {
			m.openKill(actions.SIGTERM)
			return m, nil
		}
		if key.Matches(msg, m.keys.KillForce) {
			m.openKill(actions.SIGKILL)
			return m, nil
		}
		if key.Matches(msg, m.keys.Renice) {
			m.openRenice()
			return m, nil
		}
		if sortKey, ok := m.sortKey(msg); ok {
			m.changeSort(sortKey)
			return m, nil
		}
		m.navigate(msg)
	case tea.WindowSizeMsg:
		m.width = max(msg.Width, 1)
		m.height = max(msg.Height, 1)
		m.ensureSelectionVisible()
	case tickMsg:
		commands := []tea.Cmd{tickCmd()}
		if !m.collecting {
			m.collecting = true
			commands = append(commands, m.collectCmd())
		}
		return m, tea.Batch(commands...)
	case collectMsg:
		m.collecting = false
		if msg.err != nil {
			m.statusErr = msg.err
			return m, nil
		}
		m.statusErr = nil
		m.applySnapshot(msg.snapshot)
	case actionResultMsg:
		m.status = actionStatus(msg)
	}

	return m, nil
}

func (m Model) View() string {
	header := m.renderHeader()
	header = lipgloss.NewStyle().Bold(true).Render(ansi.Truncate(header, m.width, ""))

	status := fmt.Sprintf("%d processos", len(m.processes))
	if m.options.Filter != "" {
		status = fmt.Sprintf(
			"%d de %d processos • filtro: %q",
			len(m.processes),
			len(m.snapshot.Processes),
			m.options.Filter,
		)
	}
	if m.statusErr != nil {
		errorStatus := "erro ao atualizar: " + m.statusErr.Error()
		if m.options.Filter == "" {
			status = errorStatus
		} else {
			status += " • " + errorStatus
		}
	}
	if m.status != "" {
		status = m.status
		if m.statusErr != nil {
			status += " • erro ao atualizar: " + m.statusErr.Error()
		}
	}

	base := strings.Join([]string{
		header,
		renderTable(m.processes, m.cursor, m.offset, m.visibleRows(), m.width, m.options),
		ansi.Truncate(status, m.width, ""),
		ansi.Truncate(m.keys.footer(), m.width, ""),
	}, "\n")

	// SEAM: modos interativos são desenhados aqui por cima da tabela.
	switch m.mode {
	case modeSearch:
		return renderSearchBar(base, m.options.Filter, m.width)
	case modeKill:
		return renderKillDialog(base, m.dialogTarget, m.dialogSignal, m.width)
	case modeRenice:
		return renderReniceDialog(base, m.dialogTarget, m.niceInput, m.dialogError, m.width)
	}
	return base
}

func (m Model) renderHeader() string {
	numeric := fmt.Sprintf(
		"CPU %5.1f%%  MEM %5.1f%% (%s / %s)",
		m.snapshot.CPUPercent,
		m.snapshot.MemPercent,
		formatBytes(m.snapshot.MemUsed),
		formatBytes(m.snapshot.MemTotal),
	)
	withSparklines := fmt.Sprintf(
		"CPU %5.1f%% %s  MEM %5.1f%% %s (%s / %s)",
		m.snapshot.CPUPercent,
		m.cpuHistory.Render(sparklineWidth),
		m.snapshot.MemPercent,
		m.memHistory.Render(sparklineWidth),
		formatBytes(m.snapshot.MemUsed),
		formatBytes(m.snapshot.MemTotal),
	)
	if ansi.StringWidth(withSparklines) <= m.width {
		return withSparklines
	}
	return numeric
}

func (m Model) collectCmd() tea.Cmd {
	return func() tea.Msg {
		snapshot, err := m.collector.Collect(m.ctx)
		return collectMsg{snapshot: snapshot, err: err}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *Model) applySnapshot(snapshot proc.Snapshot) {
	if m.cpuHistory.Cap() == 0 {
		m.cpuHistory = sparkline.New(historyCapacity)
		m.memHistory = sparkline.New(historyCapacity)
	}
	m.cpuHistory.Add(snapshot.CPUPercent)
	m.memHistory.Add(snapshot.MemPercent)
	m.snapshot = snapshot
	m.applyOptions()
}

func (m *Model) applyOptions() {
	previousPosition := m.cursor
	previousPID := m.selectedPID

	m.processes = view.Apply(m.snapshot.Processes, m.options)
	if len(m.processes) == 0 {
		m.cursor = 0
		m.offset = 0
		m.selectedPID = 0
		return
	}

	// Until the user moves the cursor there is nothing worth following: the
	// first snapshot reports zero CPU for everything, so pinning whatever
	// happened to sort first would drag the view away from the top once real
	// percentages arrive.
	if !m.selectionPinned {
		m.cursor = 0
		m.offset = 0
		m.selectedPID = m.processes[0].PID
		return
	}

	selected := -1
	if previousPID != 0 {
		for index := range m.processes {
			if m.processes[index].PID == previousPID {
				selected = index
				break
			}
		}
	}
	if selected < 0 {
		selected = min(previousPosition, len(m.processes)-1)
	}
	m.cursor = max(selected, 0)
	m.selectedPID = m.processes[m.cursor].PID
	m.ensureSelectionVisible()
}

func (m *Model) navigate(msg tea.KeyMsg) {
	if len(m.processes) == 0 || m.mode != modeNormal {
		return
	}

	page := max(m.visibleRows(), 1)
	switch {
	case key.Matches(msg, m.keys.Up):
		m.cursor--
	case key.Matches(msg, m.keys.Down):
		m.cursor++
	case key.Matches(msg, m.keys.PageUp):
		m.cursor -= page
	case key.Matches(msg, m.keys.PageDown):
		m.cursor += page
	case key.Matches(msg, m.keys.Home):
		m.cursor = 0
	case key.Matches(msg, m.keys.End):
		m.cursor = len(m.processes) - 1
	default:
		return
	}

	m.cursor = min(max(m.cursor, 0), len(m.processes)-1)
	// From the first deliberate move on, the selection belongs to the user and
	// follows its process across refreshes. Before that it stays at the top.
	m.selectionPinned = true
	m.selectedPID = m.processes[m.cursor].PID
	m.ensureSelectionVisible()
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEnter:
		m.mode = modeNormal
		m.ensureSelectionVisible()
		return m, nil
	case tea.KeyEsc:
		m.mode = modeNormal
		m.options.Filter = ""
		m.reapplyOptions()
		return m, nil
	case tea.KeyBackspace:
		runes := []rune(m.options.Filter)
		if len(runes) > 0 {
			m.options.Filter = string(runes[:len(runes)-1])
			m.reapplyOptions()
		}
		return m, nil
	}

	if len(msg.Runes) > 0 {
		m.options.Filter += string(msg.Runes)
		m.reapplyOptions()
	}
	return m, nil
}

func (m Model) updateKill(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	confirm := msg.Type == tea.KeyEnter || (msg.Type == tea.KeyRunes && (string(msg.Runes) == "s" || string(msg.Runes) == "y"))
	if !confirm {
		m.closeDialog()
		return m, nil
	}

	pid := m.dialogTarget.PID
	signal := m.dialogSignal
	controller := m.controller
	m.closeDialog()
	return m, func() tea.Msg {
		return actionResultMsg{kind: actionSignal, pid: pid, signal: signal, err: controller.Signal(pid, signal)}
	}
}

func (m Model) updateRenice(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.closeDialog()
		return m, nil
	case tea.KeyBackspace:
		runes := []rune(m.niceInput)
		if len(runes) > 0 {
			m.niceInput = string(runes[:len(runes)-1])
		}
		m.dialogError = ""
		return m, nil
	case tea.KeyEnter:
		nice, err := strconv.Atoi(m.niceInput)
		if err != nil {
			m.dialogError = "Valor inválido: introduza um número inteiro entre -20 e 19."
			return m, nil
		}
		if nice < -20 || nice > 19 {
			m.dialogError = "Valor inválido: o nice tem de estar entre -20 e 19."
			return m, nil
		}

		pid := m.dialogTarget.PID
		controller := m.controller
		m.closeDialog()
		return m, func() tea.Msg {
			return actionResultMsg{kind: actionRenice, pid: pid, nice: nice, err: controller.Renice(pid, nice)}
		}
	}

	if msg.Type == tea.KeyRunes {
		m.niceInput += string(msg.Runes)
		m.dialogError = ""
	}
	return m, nil
}

func (m *Model) openKill(signal actions.Signal) {
	target, ok := m.selectedProcess()
	if !ok {
		m.status = "Nenhum processo selecionado."
		return
	}
	m.mode = modeKill
	m.dialogTarget = target
	m.dialogSignal = signal
	m.dialogError = ""
}

func (m *Model) openRenice() {
	target, ok := m.selectedProcess()
	if !ok {
		m.status = "Nenhum processo selecionado."
		return
	}
	m.mode = modeRenice
	m.dialogTarget = target
	m.niceInput = ""
	m.dialogError = ""
}

func (m *Model) closeDialog() {
	m.mode = modeNormal
	m.dialogTarget = proc.Process{}
	m.niceInput = ""
	m.dialogError = ""
}

func (m Model) selectedProcess() (proc.Process, bool) {
	for _, process := range m.processes {
		if process.PID == m.selectedPID {
			return process, true
		}
	}
	return proc.Process{}, false
}

func signalName(signal actions.Signal) string {
	if signal == actions.SIGKILL {
		return "SIGKILL"
	}
	return "SIGTERM"
}

func actionStatus(result actionResultMsg) string {
	if result.err != nil {
		switch {
		case errors.Is(result.err, actions.ErrNotPermitted):
			return "Sem permissão: pode ser necessário usar sudo/privilégios para atuar sobre processos de outros utilizadores."
		case errors.Is(result.err, actions.ErrNoSuchProcess):
			return "O processo já não existe (provavelmente terminou entretanto)."
		case errors.Is(result.err, actions.ErrInvalidNice):
			return "Valor de nice inválido: está fora do intervalo permitido [-20, 19]."
		}
		if result.kind == actionSignal {
			return fmt.Sprintf("Erro ao enviar %s ao processo %d: %v", signalName(result.signal), result.pid, result.err)
		}
		return fmt.Sprintf("Erro ao alterar o nice do processo %d: %v", result.pid, result.err)
	}
	if result.kind == actionSignal {
		return fmt.Sprintf("%s enviado ao processo %d com sucesso.", signalName(result.signal), result.pid)
	}
	return fmt.Sprintf("Nice do processo %d alterado para %d com sucesso.", result.pid, result.nice)
}

func (m Model) sortKey(msg tea.KeyMsg) (view.SortKey, bool) {
	switch {
	case key.Matches(msg, m.keys.SortCPU):
		return view.SortCPU, true
	case key.Matches(msg, m.keys.SortMem):
		return view.SortMem, true
	case key.Matches(msg, m.keys.SortPID):
		return view.SortPID, true
	case key.Matches(msg, m.keys.SortName):
		return view.SortName, true
	case key.Matches(msg, m.keys.SortUser):
		return view.SortUser, true
	default:
		return view.SortCPU, false
	}
}

func (m *Model) changeSort(sortKey view.SortKey) {
	if m.options.Key == sortKey {
		m.options.Descending = !m.options.Descending
	} else {
		m.options.Key = sortKey
		m.options.Descending = sortKey == view.SortCPU || sortKey == view.SortMem
	}
	m.reapplyOptions()
}

func (m *Model) reapplyOptions() {
	m.applyOptions()
}

func (m *Model) ensureSelectionVisible() {
	if len(m.processes) == 0 {
		m.offset = 0
		return
	}

	visible := max(m.visibleRows(), 1)
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visible {
		m.offset = m.cursor - visible + 1
	}
	maxOffset := max(len(m.processes)-visible, 0)
	m.offset = min(max(m.offset, 0), maxOffset)
}

func (m Model) visibleRows() int {
	rows := m.height - reservedRows
	if m.mode == modeSearch {
		rows--
	}
	return max(rows, 0)
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	divisor, exponent := uint64(unit), 0
	for value := bytes / unit; value >= unit && exponent < 5; value /= unit {
		divisor *= unit
		exponent++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(divisor), "KMGTPE"[exponent])
}
