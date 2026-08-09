package ui

import (
	"strings"
	"testing"

	"github.com/afonsopm/process-monitor-go/internal/proc"
)

func TestHeaderShowsHistoriesWhenTheyFit(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{CPUPercent: 25, MemPercent: 75})

	header := model.renderHeader()
	if !strings.Contains(header, "▂") || !strings.Contains(header, "▆") {
		t.Fatalf("header does not contain CPU and memory histories: %q", header)
	}
}

func TestHeaderHidesHistoriesWhenTheyDoNotFit(t *testing.T) {
	model := testModel()
	model.width = 40
	model.applySnapshot(proc.Snapshot{CPUPercent: 100, MemPercent: 100})

	header := model.renderHeader()
	if strings.ContainsAny(header, "▁▂▃▄▅▆▇█") {
		t.Fatalf("narrow header contains a sparkline: %q", header)
	}
	for _, numeric := range []string{"CPU 100.0%", "MEM 100.0%"} {
		if !strings.Contains(header, numeric) {
			t.Fatalf("narrow header does not contain %q: %q", numeric, header)
		}
	}
}

func TestChangingSortDoesNotAddHistorySamples(t *testing.T) {
	model := testModel()
	model.applySnapshot(proc.Snapshot{CPUPercent: 25, MemPercent: 75})
	model.changeSort(model.options.Key)

	if got, want := model.cpuHistory.Len(), 1; got != want {
		t.Fatalf("CPU history length after sorting = %d, want %d", got, want)
	}
	if got, want := model.memHistory.Len(), 1; got != want {
		t.Fatalf("memory history length after sorting = %d, want %d", got, want)
	}
}
