package actions

import (
	"errors"
	"syscall"
	"testing"
)

type fakeSyscaller struct {
	killErr        error
	setpriorityErr error

	killCalls        int
	setpriorityCalls int
	killPID          int
	killSignal       syscall.Signal
	priorityWhich    int
	priorityPID      int
	priorityNice     int
}

func (f *fakeSyscaller) Kill(pid int, sig syscall.Signal) error {
	f.killCalls++
	f.killPID = pid
	f.killSignal = sig
	return f.killErr
}

func (f *fakeSyscaller) Setpriority(which, who, priority int) error {
	f.setpriorityCalls++
	f.priorityWhich = which
	f.priorityPID = who
	f.priorityNice = priority
	return f.setpriorityErr
}

func TestSignalTranslatesSignals(t *testing.T) {
	tests := []struct {
		name string
		in   Signal
		want syscall.Signal
	}{
		{name: "SIGTERM", in: SIGTERM, want: syscall.SIGTERM},
		{name: "SIGKILL", in: SIGKILL, want: syscall.SIGKILL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSyscaller{}
			ctrl := &controller{syscalls: fake}

			if err := ctrl.Signal(1234, tt.in); err != nil {
				t.Fatalf("Signal() error = %v", err)
			}
			if fake.killCalls != 1 {
				t.Fatalf("Kill calls = %d, want 1", fake.killCalls)
			}
			if fake.killPID != 1234 {
				t.Errorf("Kill pid = %d, want 1234", fake.killPID)
			}
			if fake.killSignal != tt.want {
				t.Errorf("Kill signal = %v, want %v", fake.killSignal, tt.want)
			}
		})
	}
}

func TestSignalMapsSystemErrors(t *testing.T) {
	unexpected := errors.New("unexpected kill failure")
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "EPERM", err: syscall.EPERM, want: ErrNotPermitted},
		{name: "EACCES", err: syscall.EACCES, want: ErrNotPermitted},
		{name: "ESRCH", err: syscall.ESRCH, want: ErrNoSuchProcess},
		{name: "unexpected", err: unexpected, want: unexpected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSyscaller{killErr: tt.err}
			ctrl := &controller{syscalls: fake}

			err := ctrl.Signal(1234, SIGTERM)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Signal() error = %v, want errors.Is(_, %v)", err, tt.want)
			}
		})
	}
}

func TestReniceValidatesAndPassesNiceValue(t *testing.T) {
	tests := []struct {
		name      string
		nice      int
		wantCalls int
		wantErr   error
	}{
		{name: "lower boundary", nice: -20, wantCalls: 1},
		{name: "inside range", nice: 0, wantCalls: 1},
		{name: "upper boundary", nice: 19, wantCalls: 1},
		{name: "below range", nice: -21, wantErr: ErrInvalidNice},
		{name: "above range", nice: 20, wantErr: ErrInvalidNice},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSyscaller{}
			ctrl := &controller{syscalls: fake}

			err := ctrl.Renice(4321, tt.nice)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Renice() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
			if fake.setpriorityCalls != tt.wantCalls {
				t.Fatalf("Setpriority calls = %d, want %d", fake.setpriorityCalls, tt.wantCalls)
			}
			if tt.wantCalls == 1 {
				if fake.priorityWhich != syscall.PRIO_PROCESS {
					t.Errorf("Setpriority which = %d, want %d", fake.priorityWhich, syscall.PRIO_PROCESS)
				}
				if fake.priorityPID != 4321 {
					t.Errorf("Setpriority pid = %d, want 4321", fake.priorityPID)
				}
				if fake.priorityNice != tt.nice {
					t.Errorf("Setpriority nice = %d, want %d", fake.priorityNice, tt.nice)
				}
			}
		})
	}
}

func TestReniceMapsSystemErrors(t *testing.T) {
	unexpected := errors.New("unexpected setpriority failure")
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "EPERM", err: syscall.EPERM, want: ErrNotPermitted},
		{name: "EACCES", err: syscall.EACCES, want: ErrNotPermitted},
		{name: "ESRCH", err: syscall.ESRCH, want: ErrNoSuchProcess},
		{name: "unexpected", err: unexpected, want: unexpected},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeSyscaller{setpriorityErr: tt.err}
			ctrl := &controller{syscalls: fake}

			err := ctrl.Renice(4321, 5)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Renice() error = %v, want errors.Is(_, %v)", err, tt.want)
			}
		})
	}
}
