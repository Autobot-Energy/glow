package utils

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	xansi "github.com/charmbracelet/x/ansi"
	"mvdan.cc/sh/v3/shell"
)

// MermaidCommandEnvVar is the mermaid-cli command that renders diagrams to
// PNG images, by default "mmdc" (npm i -g @mermaid-js/mermaid-cli).
const MermaidCommandEnvVar = "GLOW_MMDC"

// mermaidTheme is mermaid's configuration for the kit's dark colours:
// #121416 background, #292c31 panels, #323f55 highlight.
const mermaidTheme = `{
  "theme": "base",
  "themeVariables": {
    "darkMode": true,
    "background": "#121416",
    "fontFamily": "-apple-system, BlinkMacSystemFont, Helvetica, Arial, sans-serif",
    "fontSize": "15px",
    "primaryColor": "#292c31",
    "primaryTextColor": "#dcdbd6",
    "primaryBorderColor": "#5c6269",
    "secondaryColor": "#323f55",
    "secondaryTextColor": "#dcdbd6",
    "tertiaryColor": "#1b1d21",
    "tertiaryTextColor": "#dcdbd6",
    "mainBkg": "#292c31",
    "nodeBorder": "#5c6269",
    "nodeTextColor": "#dcdbd6",
    "textColor": "#dcdbd6",
    "titleColor": "#eeede9",
    "lineColor": "#86857f",
    "clusterBkg": "#1b1d21",
    "clusterBorder": "#323f55",
    "edgeLabelBackground": "#323f55"
  },
  "flowchart": { "htmlLabels": true, "padding": 12 }
}`

// mermaidPNGScale renders images at three times their CSS size: glamour
// draws 20 image pixels a cell, so a diagram's text comes out about as tall
// as the terminal's, and it stays sharp on a Retina screen.
const mermaidPNGScale = "3"

// mermaidTimeout bounds one mermaid-cli run, which starts a headless
// browser.
const mermaidTimeout = 60 * time.Second

var (
	fenceOpen = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	// mermaidInfo matches a fence's info string that names mermaid.
	mermaidInfo = regexp.MustCompile(`^\s*\{?\s*\.?mermaid\b`)
)

// MermaidBlock is a ```mermaid fenced code block of a Markdown document.
type MermaidBlock struct {
	// Source is the diagram's mermaid source.
	Source string
	// start and end are the block's first and last line, fences included.
	start, end int
}

// MermaidBlocks returns the top-level ```mermaid blocks of md, not those
// inside other fenced code blocks.
func MermaidBlocks(md string) []MermaidBlock {
	lines := strings.Split(md, "\n")
	var blocks []MermaidBlock
	for i := 0; i < len(lines); i++ {
		m := fenceOpen.FindStringSubmatch(lines[i])
		if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
			continue
		}
		fence, info := m[1], m[2]
		end := len(lines) // an unclosed fence runs to the end
		for j := i + 1; j < len(lines); j++ {
			if isClosingFence(lines[j], fence) {
				end = j
				break
			}
		}
		if mermaidInfo.MatchString(info) {
			last := min(end, len(lines)-1)
			body := ""
			if i+1 <= last && i+1 < end {
				body = strings.Join(lines[i+1:end], "\n")
			}
			blocks = append(blocks, MermaidBlock{Source: body, start: i, end: last})
		}
		i = end
	}
	return blocks
}

// isClosingFence reports whether line closes a code block opened by fence:
// up to three spaces, at least as many of the fence's characters, and
// nothing else but spaces.
func isClosingFence(line, fence string) bool {
	s := strings.TrimLeft(line, " ")
	if len(line)-len(s) > 3 {
		return false
	}
	s = strings.TrimRight(s, " \t\r")
	return len(s) >= len(fence) && strings.Trim(s, fence[:1]) == ""
}

// MermaidOptions say how to draw a document's mermaid diagrams.
type MermaidOptions struct {
	// Images draws diagrams as PNG images, rendered by mermaid-cli, for
	// terminals that show images. Diagrams whose image isn't rendered yet,
	// or can't be, are drawn as box text.
	Images bool
	// CachedOnly uses only images rendered before, so that rendering the
	// document doesn't wait for mermaid-cli; RenderMermaidImages renders
	// the rest.
	CachedOnly bool
	// Width is the width of box text, in cells; 0 for no limit.
	Width int
}

// Drawings are diagrams drawn as box text, which ExpandMermaid leaves out of
// the Markdown, so that rendering it doesn't wrap them: Splice puts them in
// the rendered document.
type Drawings map[string]string

// drawingToken marks where drawing n goes: a word of its own paragraph.
func drawingToken(n int) string {
	return fmt.Sprintf("GlowDiagram%dx7q", n)
}

// drawingStyle colours box text like the kit's code.
var drawingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#aeada6"))

// Splice puts the drawings in rendered, the document rendered from
// ExpandMermaid's Markdown, in place of the lines that mark them, at their
// indentation.
func (d Drawings) Splice(rendered string) string {
	if len(d) == 0 {
		return rendered
	}
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		plain := xansi.Strip(line)
		drawing, ok := d[strings.TrimSpace(plain)]
		if !ok {
			continue
		}
		indent := strings.Repeat(" ", len(plain)-len(strings.TrimLeft(plain, " ")))
		out := strings.Split(drawing, "\n")
		for j, l := range out {
			out[j] = indent + drawingStyle.Render(l)
		}
		lines[i] = strings.Join(out, "\n")
	}
	return strings.Join(lines, "\n")
}

// ExpandMermaid replaces the ```mermaid blocks of md with their diagrams: an
// image when opts.Images says so and mermaid-cli rendered one, else box text
// (a marker for Drawings.Splice), else, for diagrams neither can draw, the
// block as it is. pending reports diagrams drawn as box text because their
// image isn't rendered yet.
func ExpandMermaid(md string, opts MermaidOptions) (out string, drawings Drawings, pending bool) {
	blocks := MermaidBlocks(md)
	if len(blocks) == 0 {
		return md, nil, false
	}
	lines := strings.Split(md, "\n")
	var b strings.Builder
	next := 0
	for _, blk := range blocks {
		b.WriteString(strings.Join(lines[next:blk.start], "\n"))
		if blk.start > next {
			b.WriteString("\n")
		}
		drawn, ok := "", false
		if opts.Images {
			// No alt text: the style would show it as a caption.
			if path, err := mermaidImage(blk.Source, opts.CachedOnly); err == nil {
				drawn, ok = "![]("+(&url.URL{Scheme: fileScheme, Path: filepath.ToSlash(path)}).String()+")", true
			} else if errors.Is(err, errNotCached) {
				pending = true
			}
		}
		if !ok {
			var text string
			if text, ok = mermaidText(blk.Source, opts.Width); ok {
				if drawings == nil {
					drawings = Drawings{}
				}
				token := drawingToken(len(drawings))
				drawings[token] = text
				drawn = "\n" + token + "\n"
			}
		}
		if !ok {
			drawn = strings.Join(lines[blk.start:blk.end+1], "\n")
		}
		b.WriteString(drawn)
		next = blk.end + 1
		if next < len(lines) {
			b.WriteString("\n")
		}
	}
	if next < len(lines) {
		b.WriteString(strings.Join(lines[next:], "\n"))
	}
	return b.String(), drawings, pending
}

// RenderMermaidImages renders the images of md's diagrams that aren't
// cached yet. It reports whether it rendered any.
func RenderMermaidImages(md string) (bool, error) {
	var rendered bool
	var errs []error
	for _, blk := range MermaidBlocks(md) {
		if _, err := mermaidImage(blk.Source, true); err == nil {
			continue
		}
		if _, err := mermaidImage(blk.Source, false); err != nil {
			errs = append(errs, err)
			continue
		}
		rendered = true
	}
	return rendered, errors.Join(errs...)
}

// leftRight matches the header of a flowchart drawn left to right.
var leftRight = regexp.MustCompile(`(?m)^(\s*(?:flowchart|graph)\s+)(LR|RL)\b`)

// mermaidText draws a diagram as box text. A flowchart drawn left to right
// that is wider than width is drawn top down, if that is narrower.
func mermaidText(src string, width int) (string, bool) {
	text, ok := asciiDiagram(src)
	if !ok {
		return "", false
	}
	if width > 0 && textWidth(text) > width && leftRight.MatchString(src) {
		if td, ok := asciiDiagram(leftRight.ReplaceAllString(src, "${1}TD")); ok && textWidth(td) < textWidth(text) {
			text = td
		}
	}
	return text, true
}

func asciiDiagram(src string) (string, bool) {
	text, err := renderASCII(src, diagram.DefaultConfig())
	if err != nil || strings.TrimSpace(text) == "" {
		return "", false
	}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n"), true
}

func textWidth(s string) int {
	w := 0
	for _, l := range strings.Split(s, "\n") {
		w = max(w, xansi.StringWidth(l))
	}
	return w
}

// renderASCII draws a diagram with mermaid-ascii, which may panic on input
// it doesn't expect.
func renderASCII(src string, cfg *diagram.Config) (text string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mermaid-ascii: %v", r)
		}
	}()
	return render.RenderDiagram(src, cfg) //nolint:wrapcheck
}

var errNotCached = errors.New("diagram image not rendered yet")

// MermaidCacheDir is where rendered diagram images are kept, by the hash of
// their source and theme.
func MermaidCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "glow", "mermaid")
}

// mermaidImage returns the path of the diagram's PNG image, rendering it
// with mermaid-cli unless cachedOnly.
func mermaidImage(src string, cachedOnly bool) (string, error) {
	sum := sha256.Sum256([]byte(mermaidTheme + "\x00" + mermaidPNGScale + "\x00" + src))
	dir := MermaidCacheDir()
	path := filepath.Join(dir, hex.EncodeToString(sum[:16])+".png")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	if cachedOnly {
		return "", errNotCached
	}

	args, err := mermaidCommand()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("mermaid cache: %w", err)
	}
	tmp, err := os.MkdirTemp(dir, "render-")
	if err != nil {
		return "", fmt.Errorf("mermaid cache: %w", err)
	}
	defer os.RemoveAll(tmp) //nolint:errcheck
	in, cfg, out := filepath.Join(tmp, "in.mmd"), filepath.Join(tmp, "config.json"), filepath.Join(tmp, "out.png")
	if err := os.WriteFile(in, []byte(src), 0o600); err != nil {
		return "", fmt.Errorf("mermaid: %w", err)
	}
	if err := os.WriteFile(cfg, []byte(mermaidTheme), 0o600); err != nil {
		return "", fmt.Errorf("mermaid: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), mermaidTimeout)
	defer cancel()
	args = append(args, "-q", "-i", in, "-o", out, "-c", cfg, "-b", "#121416", "-s", mermaidPNGScale)
	cmd := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec
	if msg, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("mermaid-cli: %w: %s", err, strings.TrimSpace(string(msg)))
	}
	if err := os.Rename(out, path); err != nil {
		return "", fmt.Errorf("mermaid: %w", err)
	}
	return path, nil
}

// mermaidCommand returns the mermaid-cli command: GLOW_MMDC, else mmdc.
func mermaidCommand() ([]string, error) {
	if s := os.Getenv(MermaidCommandEnvVar); s != "" {
		args, err := shell.Fields(s, os.Getenv)
		if err != nil || len(args) == 0 {
			return nil, fmt.Errorf("can't parse %s: %q", MermaidCommandEnvVar, s)
		}
		return args, nil
	}
	path, err := exec.LookPath("mmdc")
	if err != nil {
		return nil, errors.New("mermaid-cli (mmdc) not found: npm i -g @mermaid-js/mermaid-cli")
	}
	return []string{path}, nil
}
