package utils

import "testing"

func TestRewriteLocalLink(t *testing.T) {
	for _, tc := range []struct{ link, want string }{
		{"https://charm.land/x", "https://charm.land/x"},
		{"mailto:a@b.c", "mailto:a@b.c"},
		{"file:///Users/v/docs/plan.md", "partner://show?path=/Users/v/docs/plan.md"},
		{"file:///Users/v/my%20docs/a.go", "partner://show?path=/Users/v/my+docs/a.go"},
		{"/Users/v/notes.md#part", "partner://show?path=/Users/v/notes.md"},
		{"file:///Users/v/docs/#top", "file:///Users/v/docs/#top"},
		{"notes.md", "notes.md"},
	} {
		if got := rewriteLocalLink(tc.link, DefaultLocalLink); got != tc.want {
			t.Errorf("rewriteLocalLink(%q) = %q, want %q", tc.link, got, tc.want)
		}
	}
	if got := rewriteLocalLink("file:///a.md", "file"); got != "file:///a.md" {
		t.Errorf("format file: got %q", got)
	}
}

func TestHyperlinksEnabled(t *testing.T) {
	if !HyperlinksEnabled([]string{"GLOW_HYPERLINKS=1"}) {
		t.Error("GLOW_HYPERLINKS=1 should turn hyperlinks on")
	}
	if HyperlinksEnabled([]string{"TERM_PROGRAM=ghostty", "GLOW_HYPERLINKS=0"}) {
		t.Error("GLOW_HYPERLINKS=0 should turn hyperlinks off")
	}
	if !HyperlinksEnabled([]string{"TERM_PROGRAM=ghostty"}) {
		t.Error("Ghostty supports hyperlinks")
	}
}
