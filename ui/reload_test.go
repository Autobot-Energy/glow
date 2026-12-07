package ui

import (
	"fmt"
	"testing"
)

func lines(n int, prefix string) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s line number %d", prefix, i)
	}
	return out
}

func TestRemapTop(t *testing.T) {
	old := lines(100, "text")

	// Five lines inserted above the screen: the same text stays on top.
	inserted := append(lines(5, "new"), old...)
	if got := remapTop(old, inserted, 40, 20); got != 45 {
		t.Errorf("after an insert above: top %d, want 45", got)
	}

	// Unchanged: the same top.
	if got := remapTop(old, old, 40, 20); got != 40 {
		t.Errorf("unchanged: top %d, want 40", got)
	}

	// At the top, stay at the top.
	if got := remapTop(old, inserted, 0, 20); got != 0 {
		t.Errorf("at the top: top %d, want 0", got)
	}

	// The document got shorter than the reading position: the last page.
	if got := remapTop(old, old[:30], 60, 20); got != 10 {
		t.Errorf("shorter: top %d, want 10", got)
	}
}
