// Command pmon is a terminal process monitor that can also stop processes and
// change their priority.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/AfonsoMartins26/pmon/internal/actions"
	"github.com/AfonsoMartins26/pmon/internal/demo"
	"github.com/AfonsoMartins26/pmon/internal/proc"
	"github.com/AfonsoMartins26/pmon/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

const usage = `pmon is a terminal process monitor that can kill and renice.

Usage: pmon [--demo] [--version]

  --demo      run on a simulated machine; no real process is read or touched
  --version   print the version and exit
`

func main() {
	flag.Usage = func() { fmt.Fprint(flag.CommandLine.Output(), usage) }
	simulate := flag.Bool("demo", false, "")
	showVersion := flag.Bool("version", false, "")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "pmon: unexpected argument %q\n\n", flag.Arg(0))
		flag.Usage()
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println("pmon", version())
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	collector, controller := proc.New(), actions.New()
	if *simulate {
		machine := demo.New()
		collector, controller = machine, machine
	}

	model := ui.NewModel(ctx, collector, controller)
	if _, err := tea.NewProgram(model, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "pmon: %v\n", err)
		os.Exit(1)
	}
}

func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
