// Package proc collects process and system state from the operating system.
//
// CONTRACT FILE — frozen. Do not edit.
package proc

import (
	"context"
	"time"
)

// Process is one process as observed at a single instant.
type Process struct {
	PID  int32
	PPID int32
	User string

	// Name is the short executable name (e.g. "zsh").
	Name string
	// Command is the full command line, arguments included.
	Command string

	// CPUPercent is the share of CPU used since the *previous* snapshot,
	// not the process' cumulative average. 100 means one core saturated;
	// on a multi-core machine it may exceed 100.
	CPUPercent float64
	// MemPercent is resident memory as a percentage of total physical memory.
	MemPercent float64
	// RSS is resident set size in bytes.
	RSS uint64

	// Nice is the current scheduling priority (lower value = higher priority).
	Nice int
	// Status is the platform status string (e.g. "running", "sleeping").
	Status string
}

// Snapshot is a complete listing plus system-wide totals, taken at one instant.
type Snapshot struct {
	Taken     time.Time
	Processes []Process

	// System-wide values, for the header and the sparklines.
	CPUPercent float64 // 0..100 across all cores
	MemPercent float64 // 0..100 of physical memory
	MemTotal   uint64  // bytes
	MemUsed    uint64  // bytes
}

// Collector produces snapshots. Implementations are stateful: CPUPercent is
// derived from the delta against the previous Collect call, so the first
// snapshot a Collector returns may report zero CPU for every process.
//
// Collect must not fail merely because individual processes vanished or are
// unreadable mid-scan; such processes are skipped.
type Collector interface {
	Collect(ctx context.Context) (Snapshot, error)
}
