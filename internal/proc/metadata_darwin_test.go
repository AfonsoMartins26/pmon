//go:build darwin

package proc

import (
	"context"
	"testing"

	"github.com/shirou/gopsutil/v4/process"
)

func TestParseProcessMetadata(t *testing.T) {
	got := parseProcessMetadata(`
    1     0 root      0 Ss    15056 141:30.32 /sbin/launchd
  100     1 _trustd  -5 R      5392   0:04.81 /usr/libexec/UserEventAgent (System)
  200     1 dev       0 Z         0   0:00.00
  300     1 dev       0 S      oops   0:00.00 unreadable usage
not a process line
`)
	if len(got) != 4 {
		t.Fatalf("parsed %d processes, want 4", len(got))
	}
	launchd := got[1]
	if launchd.user != "root" || launchd.status != processSleep || launchd.usage == nil {
		t.Fatalf("launchd = %+v", launchd)
	}
	if want := (processUsage{"/sbin/launchd", 141*60 + 30.32, 15056 * 1024}); *launchd.usage != want {
		t.Errorf("launchd usage = %+v, want %+v", *launchd.usage, want)
	}
	if agent := got[100]; agent.nice != -5 || agent.usage.command != "/usr/libexec/UserEventAgent (System)" {
		t.Errorf("agent = %+v, usage %+v", agent, agent.usage)
	}
	if got[300].usage != nil {
		t.Error("usage was kept although its memory could not be parsed")
	}
}

// These two compare a scan that reads parent, user, nice and status with one
// ps call against a scan that leaves them to gopsutil, which runs ps for every
// process. Both scan the processes gopsutil can read by itself:
//
//	go test ./internal/proc -run '^$' -bench Scan -benchtime 5x
func BenchmarkScanWithOnePsCall(b *testing.B) {
	benchmarkScan(b, loadProcessMetadata)
}

func BenchmarkScanWithPsPerProcess(b *testing.B) {
	benchmarkScan(b, func(context.Context) (map[int32]*processMetadata, error) {
		return nil, nil
	})
}

func benchmarkScan(b *testing.B, load func(context.Context) (map[int32]*processMetadata, error)) {
	ctx := context.Background()
	all, err := process.ProcessesWithContext(ctx)
	if err != nil {
		b.Fatal(err)
	}
	var readable []*process.Process
	for _, p := range all {
		if _, _, err := readProcessUsage(ctx, p); err == nil {
			readable = append(readable, p)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		metadata, err := load(ctx)
		if err != nil {
			b.Fatal(err)
		}
		for _, p := range readable {
			collectProcess(ctx, p, 1<<30, metadata[p.Pid])
		}
	}
	b.ReportMetric(float64(len(readable)), "processes")
}
