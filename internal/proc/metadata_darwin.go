//go:build darwin

package proc

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// loadProcessMetadata uses one ps invocation because gopsutil's Darwin status
// accessor invokes ps separately for every process. Usage comes along for the
// processes gopsutil is not allowed to read; the rest still use gopsutil.
func loadProcessMetadata(ctx context.Context) (map[int32]*processMetadata, error) {
	output, err := exec.CommandContext(ctx, "ps", "-axo", "pid=,ppid=,user=,nice=,state=,rss=,time=,command=").Output()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		// The batch optimization is optional; callers fall back to gopsutil.
		return nil, nil
	}

	return parseProcessMetadata(string(output)), nil
}

func parseProcessMetadata(output string) map[int32]*processMetadata {
	result := make(map[int32]*processMetadata)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, pidErr := strconv.ParseInt(fields[0], 10, 32)
		ppid, ppidErr := strconv.ParseInt(fields[1], 10, 32)
		nice, niceErr := strconv.Atoi(fields[3])
		if pidErr != nil || ppidErr != nil || niceErr != nil {
			continue
		}
		metadata := &processMetadata{
			ppid:   int32(ppid),
			user:   fields[2],
			nice:   nice,
			status: processStatus(fields[4]),
		}
		kibibytes, rssErr := strconv.ParseUint(fields[5], 10, 64)
		cpuSeconds, timeErr := parseCPUTime(fields[6])
		if rssErr == nil && timeErr == nil {
			metadata.usage = &processUsage{
				command:    strings.Join(fields[7:], " "),
				cpuSeconds: cpuSeconds,
				rss:        kibibytes * 1024,
			}
		}
		result[int32(pid)] = metadata
	}
	return result
}

// parseCPUTime reads the minutes:seconds that ps prints, such as 141:30.32.
func parseCPUTime(value string) (float64, error) {
	minutes, seconds, found := strings.Cut(value, ":")
	if !found {
		return 0, fmt.Errorf("CPU time %q has no minutes", value)
	}
	wholeMinutes, err := strconv.ParseUint(minutes, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("CPU time %q: %w", value, err)
	}
	remainder, err := strconv.ParseFloat(seconds, 64)
	if err != nil {
		return 0, fmt.Errorf("CPU time %q: %w", value, err)
	}
	return float64(wholeMinutes)*60 + remainder, nil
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
