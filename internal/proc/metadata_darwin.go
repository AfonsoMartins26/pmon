//go:build darwin

package proc

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
)

// loadProcessMetadata uses one ps invocation because gopsutil's Darwin status
// accessor invokes ps separately for every process. Other per-process values
// still come from gopsutil.
func loadProcessMetadata(ctx context.Context) (map[int32]*processMetadata, error) {
	output, err := exec.CommandContext(ctx, "ps", "-axo", "pid=,ppid=,user=,nice=,state=").Output()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		// The batch optimization is optional; callers fall back to gopsutil.
		return nil, nil
	}

	result := make(map[int32]*processMetadata)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		pid, pidErr := strconv.ParseInt(fields[0], 10, 32)
		ppid, ppidErr := strconv.ParseInt(fields[1], 10, 32)
		nice, niceErr := strconv.Atoi(fields[3])
		if pidErr != nil || ppidErr != nil || niceErr != nil {
			continue
		}
		result[int32(pid)] = &processMetadata{
			ppid:   int32(ppid),
			user:   fields[2],
			nice:   nice,
			status: processStatus(fields[4]),
		}
	}
	return result, nil
}

func processStatus(state string) string {
	if state == "" {
		return ""
	}
	switch state[0] {
	case 'D', 'U':
		return processBlocked
	case 'I':
		return processIdle
	case 'R':
		return processRunning
	case 'S':
		return processSleep
	case 'T':
		return processStop
	case 'W':
		return processWait
	case 'Z':
		return processZombie
	default:
		return ""
	}
}

const (
	processBlocked = "blocked"
	processIdle    = "idle"
	processRunning = "running"
	processSleep   = "sleep"
	processStop    = "stop"
	processWait    = "wait"
	processZombie  = "zombie"
)
