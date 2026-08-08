package view

import (
	"reflect"
	"testing"

	"github.com/afonsopm/process-monitor-go/internal/proc"
)

func TestApplySortsByEveryKey(t *testing.T) {
	processes := []proc.Process{
		{PID: 30, Name: "charlie", User: "zoe", CPUPercent: 3, MemPercent: 2},
		{PID: 10, Name: "alpha", User: "maria", CPUPercent: 1, MemPercent: 3},
		{PID: 20, Name: "bravo", User: "ana", CPUPercent: 2, MemPercent: 1},
	}

	tests := []struct {
		name       string
		key        SortKey
		descending bool
		want       []int32
	}{
		{name: "CPU ascending", key: SortCPU, want: []int32{10, 20, 30}},
		{name: "CPU descending", key: SortCPU, descending: true, want: []int32{30, 20, 10}},
		{name: "memory ascending", key: SortMem, want: []int32{20, 30, 10}},
		{name: "memory descending", key: SortMem, descending: true, want: []int32{10, 30, 20}},
		{name: "PID ascending", key: SortPID, want: []int32{10, 20, 30}},
		{name: "PID descending", key: SortPID, descending: true, want: []int32{30, 20, 10}},
		{name: "name ascending", key: SortName, want: []int32{10, 20, 30}},
		{name: "name descending", key: SortName, descending: true, want: []int32{30, 20, 10}},
		{name: "user ascending", key: SortUser, want: []int32{20, 10, 30}},
		{name: "user descending", key: SortUser, descending: true, want: []int32{30, 10, 20}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Apply(processes, Options{Key: tt.key, Descending: tt.descending})
			if gotPIDs := pids(got); !reflect.DeepEqual(gotPIDs, tt.want) {
				t.Fatalf("PIDs = %v, want %v", gotPIDs, tt.want)
			}
		})
	}
}

func TestApplyFilters(t *testing.T) {
	processes := []proc.Process{
		{PID: 10, Name: "NameMatch", Command: "ordinary command", User: "alice"},
		{PID: 20, Name: "worker", Command: "/USR/bin/CommandMatch --flag", User: "bob"},
		{PID: 30, Name: "helper", Command: "another command", User: "UserMatch"},
	}

	tests := []struct {
		name   string
		filter string
		want   []int32
	}{
		{name: "empty keeps all", filter: "", want: []int32{10, 20, 30}},
		{name: "no results", filter: "absent", want: []int32{}},
		{name: "case insensitive name", filter: "nAmEmAtCh", want: []int32{10}},
		{name: "case insensitive command", filter: "commandmatch", want: []int32{20}},
		{name: "case insensitive user", filter: "uSeRmAtCh", want: []int32{30}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Apply(processes, Options{Key: SortPID, Filter: tt.filter})
			if gotPIDs := pids(got); !reflect.DeepEqual(gotPIDs, tt.want) {
				t.Fatalf("PIDs = %v, want %v", gotPIDs, tt.want)
			}
		})
	}
}

func TestApplyBreaksTiesByPIDAscending(t *testing.T) {
	processes := []proc.Process{
		{PID: 30, Name: "same", User: "same", CPUPercent: 1, MemPercent: 1},
		{PID: 10, Name: "same", User: "same", CPUPercent: 1, MemPercent: 1},
		{PID: 20, Name: "same", User: "same", CPUPercent: 1, MemPercent: 1},
	}

	for _, key := range []SortKey{SortCPU, SortMem, SortName, SortUser} {
		for _, descending := range []bool{false, true} {
			got := Apply(processes, Options{Key: key, Descending: descending})
			want := []int32{10, 20, 30}
			if gotPIDs := pids(got); !reflect.DeepEqual(gotPIDs, want) {
				t.Errorf("key %v descending %v: PIDs = %v, want %v", key, descending, gotPIDs, want)
			}
		}
	}
}

func TestApplyDoesNotModifyInput(t *testing.T) {
	processes := []proc.Process{
		{PID: 30, PPID: 3, User: "alice", Name: "third", Command: "cmd 3", CPUPercent: 3, MemPercent: 1, RSS: 300, Nice: 2, Status: "running"},
		{PID: 10, PPID: 1, User: "bob", Name: "first", Command: "cmd 1", CPUPercent: 1, MemPercent: 3, RSS: 100, Nice: 0, Status: "sleeping"},
		{PID: 20, PPID: 2, User: "carol", Name: "second", Command: "cmd 2", CPUPercent: 2, MemPercent: 2, RSS: 200, Nice: 1, Status: "idle"},
	}
	wantInput := append([]proc.Process(nil), processes...)

	got := Apply(processes, Options{Key: SortCPU, Descending: true})
	got[0].Name = "changed result"

	if !reflect.DeepEqual(processes, wantInput) {
		t.Fatalf("input changed:\n got: %#v\nwant: %#v", processes, wantInput)
	}
}

func pids(processes []proc.Process) []int32 {
	result := make([]int32, len(processes))
	for i, process := range processes {
		result[i] = process.PID
	}
	return result
}
