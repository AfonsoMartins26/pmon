package demo

import (
	"context"
	"errors"
	"testing"

	"github.com/AfonsoMartins26/pmon/internal/actions"
	"github.com/AfonsoMartins26/pmon/internal/proc"
)

var (
	_ proc.Collector     = (*Machine)(nil)
	_ actions.Controller = (*Machine)(nil)
)

func TestSignalRemovesTheProcessAndLowersCPU(t *testing.T) {
	machine := New()
	before := collect(t, machine)
	if err := machine.Signal(4821, actions.SIGTERM); err != nil {
		t.Fatal(err)
	}
	after := collect(t, machine)

	if _, ok := find(after, 4821); ok {
		t.Error("signalled process is still listed")
	}
	if after.CPUPercent >= before.CPUPercent {
		t.Errorf("system CPU went from %.1f to %.1f, want it to drop", before.CPUPercent, after.CPUPercent)
	}
	if err := machine.Signal(4821, actions.SIGTERM); !errors.Is(err, actions.ErrNoSuchProcess) {
		t.Errorf("second signal error = %v, want ErrNoSuchProcess", err)
	}
}

func TestReniceChangesTheNiceValue(t *testing.T) {
	machine := New()
	if err := machine.Renice(5107, 10); err != nil {
		t.Fatal(err)
	}
	if process, _ := find(collect(t, machine), 5107); process.Nice != 10 {
		t.Errorf("nice = %d, want 10", process.Nice)
	}
}

func TestRefusalsMatchARealSystem(t *testing.T) {
	machine := New()
	for name, tt := range map[string]struct{ got, want error }{
		"signal another user":  {machine.Signal(1, actions.SIGKILL), actions.ErrNotPermitted},
		"renice another user":  {machine.Renice(1, 5), actions.ErrNotPermitted},
		"raise the priority":   {machine.Renice(5107, -5), actions.ErrNotPermitted},
		"nice out of range":    {machine.Renice(5107, 20), actions.ErrInvalidNice},
		"renice a missing PID": {machine.Renice(99999, 5), actions.ErrNoSuchProcess},
	} {
		if !errors.Is(tt.got, tt.want) {
			t.Errorf("%s: error = %v, want %v", name, tt.got, tt.want)
		}
	}
}

func collect(t *testing.T, machine *Machine) proc.Snapshot {
	t.Helper()
	snapshot, err := machine.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func find(snapshot proc.Snapshot, pid int32) (proc.Process, bool) {
	for _, process := range snapshot.Processes {
		if process.PID == pid {
			return process, true
		}
	}
	return proc.Process{}, false
}
