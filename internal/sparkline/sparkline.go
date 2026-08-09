// Package sparkline stores and renders fixed-scale percentage histories.
package sparkline

import (
	"math"
	"strings"
)

const blocks = "▁▂▃▄▅▆▇█"

// Buffer is a fixed-capacity circular buffer of percentage values.
type Buffer struct {
	values []float64
	start  int
	length int
}

// New returns an empty Buffer with the requested capacity.
func New(capacity int) Buffer {
	if capacity <= 0 {
		return Buffer{}
	}
	return Buffer{values: make([]float64, capacity)}
}

// Add appends value, discarding the oldest value when the buffer is full.
func (b *Buffer) Add(value float64) {
	if len(b.values) == 0 {
		return
	}
	if b.length < len(b.values) {
		index := (b.start + b.length) % len(b.values)
		b.values[index] = value
		b.length++
		return
	}
	b.values[b.start] = value
	b.start = (b.start + 1) % len(b.values)
}

// Len returns the number of values currently stored.
func (b Buffer) Len() int {
	return b.length
}

// Cap returns the maximum number of values the buffer can store.
func (b Buffer) Cap() int {
	return len(b.values)
}

// Render returns the newest values as a fixed-width sparkline. Values are
// plotted against the fixed percentage scale 0..100.
func (b Buffer) Render(width int) string {
	if width <= 0 {
		return ""
	}

	visible := min(b.length, width)
	var rendered strings.Builder
	rendered.Grow(width * 3)
	rendered.WriteString(strings.Repeat(" ", width-visible))

	first := b.length - visible
	for index := first; index < b.length; index++ {
		value := b.values[(b.start+index)%len(b.values)]
		rendered.WriteRune(blockFor(value))
	}
	return rendered.String()
}

func blockFor(value float64) rune {
	if math.IsNaN(value) || value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	index := int(value * 7 / 100)
	return []rune(blocks)[index]
}
