package proc

import "time"

// cpuDelta keeps the accumulated process CPU time observed at the previous
// snapshot. Process CPU percentages intentionally use wall-clock elapsed time,
// so 100 means one fully occupied core.
type cpuDelta struct {
	when  time.Time
	times map[int32]float64
}

func (d *cpuDelta) percentages(when time.Time, current map[int32]float64) map[int32]float64 {
	result := make(map[int32]float64, len(current))
	elapsed := when.Sub(d.when).Seconds()

	for pid, total := range current {
		previous, ok := d.times[pid]
		if !ok || elapsed <= 0 || total <= previous {
			result[pid] = 0
			continue
		}
		result[pid] = (total - previous) / elapsed * 100
	}

	d.when = when
	d.times = current
	return result
}
