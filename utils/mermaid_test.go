package utils

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

const flowchart = "flowchart LR\n  subgraph one[First]\n    A[Start] --> B{Ok?}\n  end\n  B -->|yes| C[Done]\n"

func TestMermaidBlocks(t *testing.T) {
	md := "# Doc\n\n```mermaid\n" + flowchart + "```\n\n" +
		"````markdown\n```mermaid\nnot a diagram\n```\n````\n\n" +
		"~~~ mermaid\ngraph TD\n  X --> Y\n~~~\n"
	blocks := MermaidBlocks(md)
	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d: %+v", len(blocks), blocks)
	}
	if blocks[0].Source != strings.TrimSuffix(flowchart, "\n") {
		t.Errorf("first block: %q", blocks[0].Source)
	}
	if blocks[1].Source != "graph TD\n  X --> Y" {
		t.Errorf("second block: %q", blocks[1].Source)
	}
}

func TestExpandMermaidAsText(t *testing.T) {
	md := "Before.\n\n```mermaid\n" + flowchart + "```\n\nAfter.\n"
	out, drawings, pending := ExpandMermaid(md, MermaidOptions{Width: 200})
	if pending || len(drawings) != 1 {
		t.Fatalf("expected one drawing, nothing pending; got %d, %v", len(drawings), pending)
	}
	if strings.Contains(out, "```mermaid") || !strings.Contains(out, "Before.") || !strings.Contains(out, "After.") {
		t.Errorf("unexpected markdown: %q", out)
	}
	rendered := "  Before.\n\n  " + drawingToken(0) + "  \n\n  After."
	spliced := ansi.Strip(drawings.Splice(rendered))
	for _, want := range []string{"First", "Start", "Ok?", "Done", "yes", "┌"} {
		if !strings.Contains(spliced, want) {
			t.Errorf("drawing lacks %q:\n%s", want, spliced)
		}
	}
	for _, l := range strings.Split(spliced, "\n") {
		if l != "" && !strings.HasPrefix(l, "  ") {
			t.Errorf("line not indented like the document: %q", l)
		}
	}
}

func TestExpandMermaidNarrowGoesTopDown(t *testing.T) {
	md := "```mermaid\nflowchart LR\n  A[A long first node] --> B[A long second node] --> C[A long third node]\n```\n"
	_, wide, _ := ExpandMermaid(md, MermaidOptions{Width: 0})
	_, narrow, _ := ExpandMermaid(md, MermaidOptions{Width: 40})
	if textWidth(narrow[drawingToken(0)]) >= textWidth(wide[drawingToken(0)]) {
		t.Errorf("expected a narrower, top-down drawing:\n%s", narrow[drawingToken(0)])
	}
}

func TestExpandMermaidKeepsWhatItCantDraw(t *testing.T) {
	md := "```mermaid\nthis is not mermaid at all\n```\n"
	out, drawings, _ := ExpandMermaid(md, MermaidOptions{})
	if len(drawings) != 0 || out != md {
		t.Errorf("expected the block kept, got %q", out)
	}
}

func TestExpandMermaidImagesPendingWhenNotCached(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	md := "```mermaid\n" + flowchart + "```\n"
	_, drawings, pending := ExpandMermaid(md, MermaidOptions{Images: true, CachedOnly: true})
	if !pending || len(drawings) != 1 {
		t.Errorf("expected box text while the image is pending, got pending=%v drawings=%d", pending, len(drawings))
	}
}
