package ui

import (
	"fmt"
	"strings"

	"github.com/AfonsoMartins26/pmon/internal/actions"
	"github.com/AfonsoMartins26/pmon/internal/proc"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// maxDialogWidth keeps a long command line from stretching the dialog across
// the whole terminal.
const maxDialogWidth = 72

func renderKillDialog(base string, target proc.Process, signal actions.Signal, width int) string {
	return renderDialog(base, []string{
		dangerStyle.Bold(true).Render("Confirm " + signalName(signal)),
		fmt.Sprintf("PID: %d  User: %s", target.PID, target.User),
		"Command: " + commandOf(target),
		mutedStyle.Render("y/Enter confirms • any other key cancels"),
	}, dangerColor, width)
}

func renderReniceDialog(base string, target proc.Process, input, validationError string, width int) string {
	lines := []string{
		accentStyle.Bold(true).Render(fmt.Sprintf("Renice PID %d", target.PID)),
		"Command: " + commandOf(target),
		fmt.Sprintf("Current value: %d", target.Nice),
		"New value [-20, 19]: " + input + "▏",
	}
	if validationError != "" {
		lines = append(lines, dangerStyle.Render(validationError))
	}
	lines = append(lines, mutedStyle.Render("Enter applies • Esc cancels"))
	return renderDialog(base, lines, accentColor, width)
}

func renderDialog(base string, lines []string, border lipgloss.TerminalColor, width int) string {
	contentWidth := max(min(width, maxDialogWidth)-4, 1)
	for index := range lines {
		lines[index] = ansi.Truncate(lines[index], contentWidth, "…")
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1).
		MaxWidth(max(width, 1)).
		Render(strings.Join(lines, "\n"))
	return overlay(base, box, width)
}

// overlay centers box on top of base without changing the number of lines.
// Bubble Tea drops lines from the top of a view taller than the terminal, so a
// dialog that pushed the table down would scroll itself out of sight. The rest
// of the screen is dimmed because its keys do nothing while a dialog is open.
func overlay(base, box string, width int) string {
	baseLines := strings.Split(base, "\n")
	boxLines := strings.Split(box, "\n")
	boxWidth := lipgloss.Width(box)
	left := max((width-boxWidth)/2, 0)
	top := max((len(baseLines)-len(boxLines))/2, 0)

	for index, line := range baseLines {
		plain := ansi.Strip(line)
		row := index - top
		if row < 0 || row >= len(boxLines) {
			baseLines[index] = dimStyle.Render(plain)
			continue
		}
		before := fitCell(plain, left, false)
		after := ansi.TruncateLeft(plain, left+boxWidth, "")
		baseLines[index] = dimStyle.Render(before) + boxLines[row] + dimStyle.Render(after)
	}
	return strings.Join(baseLines, "\n")
}

func commandOf(process proc.Process) string {
	if process.Command == "" {
		return process.Name
	}
	return process.Command
}
