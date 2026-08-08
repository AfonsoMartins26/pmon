package view

import (
	"cmp"
	"slices"
	"strings"

	"github.com/afonsopm/process-monitor-go/internal/proc"
)

// Apply returns a filtered and ordered copy of procs.
func Apply(procs []proc.Process, opts Options) []proc.Process {
	result := make([]proc.Process, 0, len(procs))
	if opts.Filter == "" {
		result = append(result, procs...)
	} else {
		filter := strings.ToLower(opts.Filter)
		for _, process := range procs {
			if containsFold(process.Name, filter) ||
				containsFold(process.Command, filter) ||
				containsFold(process.User, filter) {
				result = append(result, process)
			}
		}
	}

	slices.SortFunc(result, func(a, b proc.Process) int {
		order := compareByKey(a, b, opts.Key)
		if order != 0 {
			if opts.Descending {
				return -order
			}
			return order
		}
		return cmp.Compare(a.PID, b.PID)
	})

	return result
}

// filter is already lower-cased so it is allocated only once per Apply call.
func containsFold(value, filter string) bool {
	return strings.Contains(strings.ToLower(value), filter)
}

func compareByKey(a, b proc.Process, key SortKey) int {
	switch key {
	case SortCPU:
		return cmp.Compare(a.CPUPercent, b.CPUPercent)
	case SortMem:
		return cmp.Compare(a.MemPercent, b.MemPercent)
	case SortPID:
		return cmp.Compare(a.PID, b.PID)
	case SortName:
		return cmp.Compare(a.Name, b.Name)
	case SortUser:
		return cmp.Compare(a.User, b.User)
	default:
		return cmp.Compare(a.PID, b.PID)
	}
}
