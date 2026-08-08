//go:build linux

package proc

import "context"

// Linux's gopsutil accessors read procfs directly and do not spawn a command
// for every status lookup, so no separate batch is needed.
func loadProcessMetadata(context.Context) (map[int32]*processMetadata, error) {
	return nil, nil
}
