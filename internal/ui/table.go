package ui

import (
	"fmt"
	"strings"

	"github.com/afonsopm/process-monitor-go/internal/proc"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	pidWidth     = 7
	userWidth    = 10
	percentWidth = 7
	rowPrefix    = 2
)

var (
	tableHeaderStyle = lipgloss.NewStyle().Bold(true).Underline(true)
	selectedRowStyle = lipgloss.NewStyle().Reverse(true)
)

// renderTable is deliberately limited to the table header and process rows.
func renderTable(processes []proc.Process, selected, offset, visibleRows, width int) string {
	commandWidth := width - rowPrefix - pidWidth - userWidth - 2*percentWidth - 4
	if commandWidth < 1 {
		commandWidth = 1
	}

	header := formatTableRow("  ", "PID", "USER", "CPU%", "MEM%", "COMMAND", commandWidth)
	lines := []string{tableHeaderStyle.Render(ansi.Truncate(header, max(width, 1), ""))}

	end := min(offset+visibleRows, len(processes))
	for index := offset; index < end; index++ {
		process := processes[index]
		command := process.Command
		if command == "" {
			command = process.Name
		}
		prefix := "  "
		if index == selected {
			prefix = "> "
		}
		line := formatTableRow(
			prefix,
			fmt.Sprintf("%d", process.PID),
			process.User,
			fmt.Sprintf("%.1f", process.CPUPercent),
			fmt.Sprintf("%.1f", process.MemPercent),
			command,
			commandWidth,
		)
		line = ansi.Truncate(line, max(width, 1), "")
		if index == selected {
			line = selectedRowStyle.Render(line)
		}
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func formatTableRow(prefix, pid, user, cpu, memory, command string, commandWidth int) string {
	return prefix +
		fitCell(pid, pidWidth, true) + " " +
		fitCell(user, userWidth, false) + " " +
		fitCell(cpu, percentWidth, true) + " " +
		fitCell(memory, percentWidth, true) + " " +
		ansi.Truncate(command, commandWidth, "")
}

func fitCell(value string, width int, rightAligned bool) string {
	value = ansi.Truncate(value, width, "")
	padding := max(width-lipgloss.Width(value), 0)
	if rightAligned {
		return strings.Repeat(" ", padding) + value
	}
	return value + strings.Repeat(" ", padding)
}
