package ui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// readingPosition is where the reader was in a document before it was
// rendered again, e.g. because its file changed: the rendered lines, without
// styling, and the index of the top line on screen.
type readingPosition struct {
	lines []string
	top   int
	body  string
}

// plainLines returns rendered content's lines without styling or trailing
// spaces, for comparing renders.
func plainLines(content string) []string {
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(ansi.Strip(l), " ")
	}
	return lines
}

// remapTop returns the top line in next, the new render, for a reader whose
// top line was top in old, with view lines on screen: the top stays the top;
// the same line if the screen starts the same; else where the first line on
// screen (then the lines above it) that is unique and found in the new
// render went, nearest its old place; else the same line number.
func remapTop(old, next []string, top, view int) int {
	last := max(0, len(next)-view)
	clamp := func(n int) int { return max(0, min(n, last)) }
	if top <= 0 {
		return 0
	}
	if k := min(view, 8); top+k <= len(old) && top+k <= len(next) && slices.Equal(old[top:top+k], next[top:top+k]) {
		return clamp(top)
	}

	seen := map[string]int{}
	for _, l := range old {
		seen[l]++
	}
	where := map[string][]int{}
	for j, l := range next {
		where[l] = append(where[l], j)
	}
	var candidates []int
	for i := top; i < min(top+view, len(old)); i++ {
		candidates = append(candidates, i)
	}
	for i := top - 1; i >= max(top-300, 0); i-- {
		candidates = append(candidates, i)
	}
	for _, i := range candidates {
		if i >= len(old) {
			continue
		}
		line := old[i]
		if len(strings.TrimSpace(line)) < 4 || seen[line] != 1 || len(where[line]) == 0 {
			continue
		}
		j := where[line][0]
		for _, h := range where[line] {
			if abs(h-i) < abs(j-i) {
				j = h
			}
		}
		return clamp(j - (i - top))
	}
	return clamp(top)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
