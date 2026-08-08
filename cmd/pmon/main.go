// Command pmon is an interactive process monitor: htop, but with actions.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/afonsopm/process-monitor-go/internal/actions"
	"github.com/afonsopm/process-monitor-go/internal/proc"
	"github.com/afonsopm/process-monitor-go/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	model := ui.NewModel(ctx, proc.New(), actions.New())
	if _, err := tea.NewProgram(model, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "pmon: %v\n", err)
		os.Exit(1)
	}
}
