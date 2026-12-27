package proc

import (
	"context"
	"math"
	"os"
	"testing"
	"time"
)

func TestCPUDeltaPercentages(t *testing.T) {
	t0 := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	delta := cpuDelta{}

	first := delta.percentages(t0, map[int32]float64{10: 2, 20: 8})
	if first[10] != 0 || first[20] != 0 {
		t.Fatalf("first sample = %v, want all zero", first)
	}

	second := delta.percentages(t0.Add(2*time.Second), map[int32]float64{
		10: 3, // one CPU second in two wall-clock seconds
		20: 8, // no CPU time consumed
		30: 4, // newly observed process
	})
	if math.Abs(second[10]-50) > 1e-9 {
		t.Errorf("PID 10 CPU = %v, want 50", second[10])
	}
	if second[20] != 0 {
		t.Errorf("PID 20 CPU = %v, want 0", second[20])
	}
	if second[30] != 0 {
		t.Errorf("new PID CPU = %v, want 0", second[30])
	}

	reset := delta.percentages(t0.Add(3*time.Second), map[int32]float64{10: 0.25})
	if reset[10] != 0 {
		t.Errorf("reset CPU counter = %v, want 0", reset[10])
	}
}

func TestCollectIncludesCurrentProcess(t *testing.T) {
	snapshot, err := New().Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error: %v", err)
	}

	wantPID := int32(os.Getpid())
	for _, process := range snapshot.Processes {
		if process.PID == wantPID {
			return
		}
	}
	t.Fatalf("current PID %d not found among %d processes", wantPID, len(snapshot.Processes))
}

func TestCollectHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := New().Collect(ctx)
	if err != context.Canceled {
		t.Fatalf("Collect() error = %v, want %v", err, context.Canceled)
	}
}

// PID 1 belongs to root. macOS does not let other users read its usage
// directly, and pmon used to leave such processes out without saying so.
func TestCollectIncludesProcessesOfOtherUsers(t *testing.T) {
	snapshot, err := New().Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, process := range snapshot.Processes {
		if process.PID == 1 {
			if process.User != "root" || process.Command == "" || process.RSS == 0 {
				t.Fatalf("PID 1 is incomplete: %+v", process)
			}
			return
		}
	}
	t.Fatal("PID 1 is missing from the list")
}
