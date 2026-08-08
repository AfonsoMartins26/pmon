// Package actions applies destructive or privileged operations to processes:
// sending signals and changing scheduling priority.
//
// CONTRACT FILE — frozen. Do not edit.
package actions

import "errors"

// Signal is the subset of signals the UI can send.
type Signal int

const (
	// SIGTERM asks a process to terminate.
	SIGTERM Signal = iota
	// SIGKILL forcibly terminates a process.
	SIGKILL
)

// Errors the UI distinguishes when reporting failures to the user.
var (
	// ErrNotPermitted means the OS refused the operation, typically because
	// the process belongs to another user and we are not root.
	ErrNotPermitted = errors.New("operation not permitted")
	// ErrNoSuchProcess means the PID no longer exists.
	ErrNoSuchProcess = errors.New("no such process")
	// ErrInvalidNice means the requested nice value is outside [-20, 19].
	ErrInvalidNice = errors.New("nice value out of range")
)

// Controller applies actions to a process by PID.
//
// Implementations must map OS-level failures onto the sentinel errors above
// using errors.Join or fmt.Errorf("%w"), so callers can errors.Is them.
type Controller interface {
	// Signal sends sig to the process pid.
	Signal(pid int32, sig Signal) error
	// Renice sets the process' nice value. Valid range is [-20, 19];
	// lowering it below the current value usually requires privileges.
	Renice(pid int32, nice int) error
}
