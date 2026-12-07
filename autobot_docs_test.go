package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestSampleDocs renders the sample documents in testdata/docs as the CLI
// does, at a narrow width, and checks what each one is there to show.
func TestSampleDocs(t *testing.T) {
	t.Setenv("GLOW_HYPERLINKS", "1")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for file, wants := range map[string][]string{
		"prose.md": {
			"This paragraph was written in an editor that wraps at seventy-two columns, so every line of its",
			"• the viewer joins wrapped lines\n",
		},
		"tables.md": {
			"# │ Repo", "api-gateway-production", "Identifier: api-gateway-production",
		},
		"diagram.md": {"┌", "Agent writes docs/plan.md"},
		"links.md":   {"partner://show?path=", "https://github.com/Autobot-Energy/glow"},
	} {
		t.Run(file, func(t *testing.T) {
			var out bytes.Buffer
			if err := rootCmd.ParseFlags([]string{"-w", "100", "-s", "kit"}); err != nil {
				t.Fatal(err)
			}
			if err := executeArg(rootCmd, filepath.Join("testdata", "docs", file), &out); err != nil {
				t.Fatal(err)
			}
			// Without styling, but with hyperlinks' addresses.
			text := ansi.Strip(strings.NewReplacer("\x1b]8;", "[link ").Replace(out.String()))
			text = strings.Join(trimLines(text), "\n")
			for _, want := range wants {
				if !strings.Contains(text, want) && !strings.Contains(out.String(), want) {
					t.Errorf("%s lacks %q:\n%s", file, want, text)
				}
			}
		})
	}
	if _, err := os.Stat(filepath.Join("testdata", "docs", "README.md")); err != nil {
		t.Error(err)
	}
}

func trimLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return lines
}
