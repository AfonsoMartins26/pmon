package actions

import (
	"errors"
	"fmt"
	"syscall"
)

type syscaller interface {
	Kill(pid int, sig syscall.Signal) error
	Setpriority(which, who, priority int) error
}

type systemCalls struct{}

func (systemCalls) Kill(pid int, sig syscall.Signal) error {
	return syscall.Kill(pid, sig)
}

func (systemCalls) Setpriority(which, who, priority int) error {
	return syscall.Setpriority(which, who, priority)
}

type controller struct {
	syscalls syscaller
}

// New returns a controller that applies actions through operating-system
// syscalls.
func New() Controller {
	return &controller{syscalls: systemCalls{}}
}

func (c *controller) Signal(pid int32, sig Signal) error {
	var systemSignal syscall.Signal
	switch sig {
	case SIGTERM:
		systemSignal = syscall.SIGTERM
	case SIGKILL:
		systemSignal = syscall.SIGKILL
	default:
		return fmt.Errorf("signal process %d: unsupported signal %d", pid, sig)
	}

	if err := c.syscalls.Kill(int(pid), systemSignal); err != nil {
		return mapSystemError(fmt.Sprintf("signal process %d", pid), err)
	}
	return nil
}

func (c *controller) Renice(pid int32, nice int) error {
	if nice < -20 || nice > 19 {
		return fmt.Errorf("renice process %d to %d: %w", pid, nice, ErrInvalidNice)
	}

	if err := c.syscalls.Setpriority(syscall.PRIO_PROCESS, int(pid), nice); err != nil {
		return mapSystemError(fmt.Sprintf("renice process %d to %d", pid, nice), err)
	}
	return nil
}

func mapSystemError(operation string, err error) error {
	switch {
	case errors.Is(err, syscall.EPERM), errors.Is(err, syscall.EACCES):
		return fmt.Errorf("%s: %w: %v", operation, ErrNotPermitted, err)
	case errors.Is(err, syscall.ESRCH):
		return fmt.Errorf("%s: %w: %v", operation, ErrNoSuchProcess, err)
	default:
		return fmt.Errorf("%s: %w", operation, err)
	}
}
