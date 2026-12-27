package ui

import (
	"fmt"
	"strings"

	"github.com/AfonsoMartins26/pmon/internal/proc"
	"github.com/AfonsoMartins26/pmon/internal/view"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	pidWidth     = 7
	userWidth    = 10
	percentWidth = 7
	rowPrefix    = 2
)

// renderTable draws the table header and exactly visibleRows lines below it,
// so the status and key lines stay at the bottom of the terminal.
func renderTable(processes []proc.Process, selected, offset, visibleRows, width int, options view.Options) string {
	width = max(width, 1)
	commandWidth := max(width-rowPrefix-pidWidth-userWidth-2*percentWidth-4, 1)

	lines := make([]string, 0, visibleRows+1)
	lines = append(lines, ansi.Truncate(renderTableHeader(options), width, ""))

	if len(processes) == 0 && visibleRows > 0 {
		message := "No processes found."
		if options.Filter != "" {
			message = "No processes match the filter."
		}
		lines = append(lines, mutedStyle.Render(ansi.Truncate(message, width, "")))
	}

	end := min(offset+visibleRows, len(processes))
	for index := offset; index < end; index++ {
		row := renderRow(processes[index], index == selected, width, commandWidth)
		lines = append(lines, ansi.Truncate(row, width, ""))
	}

	for len(lines) < visibleRows+1 {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func renderTableHeader(options view.Options) string {
	direction := " ↑"
	if options.Descending {
		direction = " ↓"
	}
	heading := func(label string, key view.SortKey, width int, rightAligned bool) string {
		if options.Key == key {
			return accentStyle.Bold(true).Render(fitCell(label+direction, width, rightAligned))
		}
		return mutedStyle.Render(fitCell(label, width, rightAligned))
	}
	return strings.Repeat(" ", rowPrefix) + strings.Join([]string{
		heading("PID", view.SortPID, pidWidth, true),
		heading("USER", view.SortUser, userWidth, false),
		heading("CPU%", view.SortCPU, percentWidth, true),
		heading("MEM%", view.SortMem, percentWidth, true),
		heading("COMMAND", view.SortName, len("COMMAND")+2, false),
	}, " ")
}

func renderRow(process proc.Process, selected bool, width, commandWidth int) string {
	pid := fitCell(fmt.Sprintf("%d", process.PID), pidWidth, true)
	user := fitCell(process.User, userWidth, false)
	cpu := fitCell(fmt.Sprintf("%.1f", process.CPUPercent), percentWidth, true)
	memory := fitCell(fmt.Sprintf("%.1f", process.MemPercent), percentWidth, true)
	command := ansi.Truncate(commandOf(process), commandWidth, "")

	if selected {
		row := "> " + strings.Join([]string{pid, user, cpu, memory, command}, " ")
		return selectedRowStyle.Render(fitCell(row, width, false))
	}
	return "  " + strings.Join([]string{
		mutedStyle.Render(pid),
		mutedStyle.Render(user),
		loadStyle(process.CPUPercent).Render(cpu),
		memory,
		command,
	}, " ")
}

func fitCell(value string, width int, rightAligned bool) string {
	value = ansi.Truncate(value, width, "")
	padding := max(width-lipgloss.Width(value), 0)
	if rightAligned {
		return strings.Repeat(" ", padding) + value
	}
	return value + strings.Repeat(" ", padding)
}
