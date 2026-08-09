package sparkline

import "testing"

func TestBufferDiscardsOldestValuesAtCapacity(t *testing.T) {
	buffer := New(3)
	for _, value := range []float64{0, 25, 50, 75} {
		buffer.Add(value)
	}

	if got, want := buffer.Len(), 3; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	if got, want := buffer.Render(3), "▂▄▆"; got != want {
		t.Fatalf("Render(3) = %q, want %q", got, want)
	}
}

func TestRenderAlignsShortHistoryToRight(t *testing.T) {
	buffer := New(5)
	buffer.Add(0)
	buffer.Add(100)

	if got, want := buffer.Render(5), "   ▁█"; got != want {
		t.Fatalf("Render(5) = %q, want %q", got, want)
	}
}

func TestRenderEmptyBufferReturnsSpaces(t *testing.T) {
	if got, want := New(4).Render(4), "    "; got != want {
		t.Fatalf("Render(4) = %q, want %q", got, want)
	}
}

func TestRenderUsesFixedPercentageScale(t *testing.T) {
	buffer := New(3)
	buffer.Add(0)
	buffer.Add(50)
	buffer.Add(100)

	if got, want := buffer.Render(3), "▁▄█"; got != want {
		t.Fatalf("Render(3) = %q, want %q", got, want)
	}
}

func TestRenderNonPositiveWidth(t *testing.T) {
	buffer := New(1)
	buffer.Add(100)
	for _, width := range []int{0, -1} {
		if got := buffer.Render(width); got != "" {
			t.Errorf("Render(%d) = %q, want empty string", width, got)
		}
	}
}
