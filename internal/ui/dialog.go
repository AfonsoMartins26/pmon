package ui

import (
	"fmt"
	"strings"

	"github.com/afonsopm/process-monitor-go/internal/actions"
	"github.com/afonsopm/process-monitor-go/internal/proc"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var dialogStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(0, 1)

func renderKillDialog(base string, target proc.Process, signal actions.Signal, width int) string {
	command := target.Command
	if command == "" {
		command = target.Name
	}
	content := strings.Join([]string{
		fmt.Sprintf("Confirmar %s", signalName(signal)),
		fmt.Sprintf("PID: %d  Utilizador: %s", target.PID, target.User),
		"Comando: " + command,
		"s/y/Enter confirma • Esc/n/outra tecla cancela",
	}, "\n")
	return renderDialog(base, content, width)
}

func renderReniceDialog(base string, target proc.Process, input, validationError string, width int) string {
	lines := []string{
		fmt.Sprintf("Alterar nice do PID %d", target.PID),
		fmt.Sprintf("Valor atual: %d", target.Nice),
		"Novo valor [-20, 19]: " + input + "▏",
	}
	if validationError != "" {
		lines = append(lines, validationError)
	}
	lines = append(lines, "Enter aplica • Esc cancela")
	return renderDialog(base, strings.Join(lines, "\n"), width)
}

func renderDialog(base, content string, width int) string {
	maxWidth := max(width-4, 1)
	lines := strings.Split(content, "\n")
	for index := range lines {
		lines[index] = ansi.Truncate(lines[index], maxWidth, "")
	}
	box := dialogStyle.MaxWidth(max(width, 1)).Render(strings.Join(lines, "\n"))

	baseLines := strings.Split(base, "\n")
	if len(baseLines) < 2 {
		return strings.Join(append(baseLines, box), "\n")
	}
	baseLines = append(baseLines[:1], append([]string{box}, baseLines[1:]...)...)
	return strings.Join(baseLines, "\n")
}
