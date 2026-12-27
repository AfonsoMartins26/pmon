// Package demo simulates a small machine, so pmon can be tried and recorded
// without reading or touching any real process.
package demo

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/AfonsoMartins26/pmon/internal/actions"
	"github.com/AfonsoMartins26/pmon/internal/proc"
)

const (
	cores       = 4
	memoryTotal = 16 << 30
	// systemMemory is the share taken by everything that is not a process.
	systemMemory = 24.0
)

type simulated struct {
	proc.Process
	baseCPU float64
	// swing is how far CPU usage drifts either side of baseCPU.
	swing float64
}

// Machine is a simulated computer. It implements both proc.Collector and
// actions.Controller, so signals and priorities act on its own processes. The
// same sequence of calls always produces the same snapshots.
type Machine struct {
	mu        sync.Mutex
	processes []simulated
	snapshots int
}

// New returns a machine with one runaway process on it.
func New() *Machine {
	p := func(pid int32, user, name, command string, cpu, swing, memory float64) simulated {
		return simulated{
			Process: proc.Process{
				PID: pid, PPID: 1, User: user, Name: name, Command: command,
				MemPercent: memory, RSS: uint64(memory / 100 * memoryTotal), Status: "running",
			},
			baseCPU: cpu,
			swing:   swing,
		}
	}
	return &Machine{processes: []simulated{
		p(4821, "dev", "node", "node ./scripts/watch.js --poll", 97.5, 2, 4.2),
		p(5107, "dev", "ffmpeg", "ffmpeg -i talk.mov -c:v libx264 talk.mp4", 61, 9, 2.6),
		p(3310, "dev", "gopls", "/usr/local/bin/gopls -mode=stdio", 15, 6, 6.8),
		p(6012, "dev", "go", "go test ./...", 8, 5, 1.4),
		p(2290, "postgres", "postgres", "postgres: checkpointer", 5.2, 2, 1.1),
		p(1874, "dev", "redis-server", "redis-server 127.0.0.1:6379", 2.6, 1, 0.9),
		p(5544, "dev", "nvim", "nvim README.md", 1.4, 0.8, 0.7),
		p(977, "dev", "tmux", "tmux: server", 0.7, 0.4, 0.3),
		p(6120, "dev", "pmon", "pmon --demo", 0.6, 0.2, 0.1),
		p(388, "root", "sshd", "/usr/sbin/sshd -D", 0.4, 0.2, 0.2),
		p(212, "root", "cron", "/usr/sbin/cron -f", 0.2, 0.1, 0.1),
		p(1412, "dev", "zsh", "-zsh", 0.1, 0.1, 0.1),
		p(1, "root", "init", "/sbin/init", 0.1, 0.1, 0.1),
	}}
}

// Collect returns the next snapshot of the simulated machine.
func (m *Machine) Collect(ctx context.Context) (proc.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return proc.Snapshot{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot := proc.Snapshot{
		Taken:      time.Now(),
		Processes:  make([]proc.Process, 0, len(m.processes)),
		MemPercent: systemMemory,
		MemTotal:   memoryTotal,
	}
	var totalCPU float64
	for _, process := range m.processes {
		// The PID offsets the wave, so processes do not all peak together.
		wave := math.Sin(float64(m.snapshots)*0.8 + float64(process.PID))
		row := process.Process
		row.CPUPercent = max(process.baseCPU+process.swing*wave, 0)
		totalCPU += row.CPUPercent
		snapshot.MemPercent += row.MemPercent
		snapshot.Processes = append(snapshot.Processes, row)
	}
	snapshot.CPUPercent = min(totalCPU/cores, 100)
	snapshot.MemUsed = uint64(snapshot.MemPercent / 100 * memoryTotal)
	m.snapshots++
	return snapshot, nil
}

// Signal ends a simulated process. Like the real thing, it is refused for
// processes that belong to someone else.
func (m *Machine) Signal(pid int32, _ actions.Signal) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	index, err := m.owned(pid)
	if err != nil {
		return fmt.Errorf("signal process %d: %w", pid, err)
	}
	m.processes = slices.Delete(m.processes, index, index+1)
	return nil
}

// Renice changes the nice value of a simulated process. Lowering it is refused,
// as it is for a real user without privileges.
func (m *Machine) Renice(pid int32, nice int) error {
	if nice < -20 || nice > 19 {
		return fmt.Errorf("renice process %d to %d: %w", pid, nice, actions.ErrInvalidNice)
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	index, err := m.owned(pid)
	if err == nil && nice < m.processes[index].Nice {
		err = actions.ErrNotPermitted
	}
	if err != nil {
		return fmt.Errorf("renice process %d to %d: %w", pid, nice, err)
	}
	m.processes[index].Nice = nice
	return nil
}

func (m *Machine) owned(pid int32) (int, error) {
	index := slices.IndexFunc(m.processes, func(p simulated) bool { return p.PID == pid })
	switch {
	case index < 0:
		return 0, actions.ErrNoSuchProcess
	case m.processes[index].User != "dev":
		return 0, actions.ErrNotPermitted
	default:
		return index, nil
	}
}
