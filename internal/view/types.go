// Package view turns a raw snapshot into the ordered, filtered slice the UI
// renders. Everything here is pure: no I/O, no OS calls, no global state.
//
// CONTRACT FILE — frozen. Do not edit.
package view

// SortKey selects the column the list is ordered by.
type SortKey int

const (
	SortCPU SortKey = iota
	SortMem
	SortPID
	SortName
	SortUser
)

// Options describes how to derive the visible list from a snapshot.
type Options struct {
	Key SortKey
	// Descending orders largest-first. The UI defaults to true for
	// SortCPU and SortMem, false for SortPID, SortName and SortUser.
	Descending bool
	// Filter keeps only processes whose Name, Command or User contains this
	// string, case-insensitively. An empty Filter keeps everything.
	Filter string
}

// The implementation must provide:
//
//	func Apply(procs []proc.Process, opts Options) []proc.Process
//
// Apply returns a new slice and must not mutate or reorder its input.
// Ties are broken by PID ascending so the ordering is stable across
// refreshes and rows do not jitter.
