package proc

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

type collector struct {
	mu    sync.Mutex
	delta cpuDelta
}

// New returns a stateful operating-system process collector.
func New() Collector {
	return &collector{}
}

func (c *collector) Collect(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}

	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Snapshot{}, contextError(ctx, fmt.Errorf("collect system memory: %w", err))
	}
	systemCPU, err := cpu.PercentWithContext(ctx, 0, false)
	if err != nil {
		return Snapshot{}, contextError(ctx, fmt.Errorf("collect system CPU: %w", err))
	}
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return Snapshot{}, contextError(ctx, fmt.Errorf("list processes: %w", err))
	}
	metadata, err := loadProcessMetadata(ctx)
	if err != nil {
		return Snapshot{}, err
	}

	taken := time.Now()
	rows := make([]Process, 0, len(processes))
	accumulated := make(map[int32]float64, len(processes))
	for _, p := range processes {
		if err := ctx.Err(); err != nil {
			return Snapshot{}, err
		}

		row, totalCPU, ok := collectProcess(ctx, p, memory.Total, metadata[p.Pid])
		if err := ctx.Err(); err != nil {
			return Snapshot{}, err
		}
		if !ok {
			continue
		}
		rows = append(rows, row)
		accumulated[row.PID] = totalCPU
	}

	c.mu.Lock()
	percentages := c.delta.percentages(taken, accumulated)
	c.mu.Unlock()
	for i := range rows {
		rows[i].CPUPercent = percentages[rows[i].PID]
	}

	snapshot := Snapshot{
		Taken:      taken,
		Processes:  rows,
		MemPercent: memory.UsedPercent,
		MemTotal:   memory.Total,
		MemUsed:    memory.Used,
	}
	if len(systemCPU) != 0 {
		snapshot.CPUPercent = systemCPU[0]
	}
	return snapshot, nil
}

func collectProcess(ctx context.Context, p *process.Process, memoryTotal uint64, metadata *processMetadata) (Process, float64, bool) {
	name, err := p.NameWithContext(ctx)
	if err != nil {
		return Process{}, 0, false
	}
	command, err := p.CmdlineWithContext(ctx)
	if err != nil {
		return Process{}, 0, false
	}
	times, err := p.TimesWithContext(ctx)
	if err != nil {
		return Process{}, 0, false
	}
	memory, err := p.MemoryInfoWithContext(ctx)
	if err != nil {
		return Process{}, 0, false
	}
	if metadata == nil {
		metadata, err = readProcessMetadata(ctx, p)
		if err != nil {
			return Process{}, 0, false
		}
	}

	if command == "" {
		command = name
	}
	var memoryPercent float64
	if memoryTotal != 0 {
		memoryPercent = float64(memory.RSS) / float64(memoryTotal) * 100
	}

	return Process{
		PID:        p.Pid,
		PPID:       metadata.ppid,
		User:       metadata.user,
		Name:       name,
		Command:    command,
		MemPercent: memoryPercent,
		RSS:        memory.RSS,
		Nice:       metadata.nice,
		Status:     metadata.status,
	}, times.User + times.System, true
}

type processMetadata struct {
	ppid   int32
	user   string
	nice   int
	status string
}

func readProcessMetadata(ctx context.Context, p *process.Process) (*processMetadata, error) {
	ppid, err := p.PpidWithContext(ctx)
	if err != nil {
		return nil, err
	}
	username, err := p.UsernameWithContext(ctx)
	if err != nil {
		return nil, err
	}
	nice, err := p.NiceWithContext(ctx)
	if err != nil {
		return nil, err
	}
	statuses, err := p.StatusWithContext(ctx)
	if err != nil {
		return nil, err
	}
	return &processMetadata{
		ppid:   ppid,
		user:   username,
		nice:   int(nice),
		status: strings.Join(statuses, ","),
	}, nil
}

func contextError(ctx context.Context, fallback error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fallback
}
