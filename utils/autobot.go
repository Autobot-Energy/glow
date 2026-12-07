package utils

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"charm.land/glamour/v2"
)

// HyperlinksEnvVar forces OSC 8 hyperlinks on ("1") or off ("0"), for
// terminals the environment doesn't identify, e.g. over ssh.
const HyperlinksEnvVar = "GLOW_HYPERLINKS"

// HyperlinksEnabled reports whether to render links as OSC 8 hyperlinks.
func HyperlinksEnabled(env []string) bool {
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok && k == HyperlinksEnvVar {
			switch v {
			case "1", "true", "on":
				return true
			case "0", "false", "off":
				return false
			}
		}
	}
	return SupportsHyperlinks(env)
}

// LocalLinkEnvVar sets the address a link to a local file opens, with
// {path} for the file's absolute path (URL-encoded). "file" keeps file://
// URLs.
const LocalLinkEnvVar = "GLOW_LOCAL_LINKS"

// DefaultLocalLink is the address a link to a local file opens: the
// partner's Mac handles the partner:// scheme and shows the file.
const DefaultLocalLink = "partner://show?path={path}"

// LocalLinkRewriter returns the function that maps a link's resolved
// address to the address its hyperlink opens: http(s) and other URLs as
// they are, local files (file:// URLs and absolute paths) through
// GLOW_LOCAL_LINKS, by default partner://show?path=ABS.
func LocalLinkRewriter() func(string) string {
	format := os.Getenv(LocalLinkEnvVar)
	if format == "" {
		format = DefaultLocalLink
	}
	return func(link string) string {
		return rewriteLocalLink(link, format)
	}
}

// fileScheme is the URL scheme of local files.
const fileScheme = "file"

func rewriteLocalLink(link, format string) string {
	if format == fileScheme {
		return link
	}
	var path string
	switch {
	case strings.HasPrefix(link, "file://"):
		u, err := url.Parse(link)
		if err != nil || (u.Fragment != "" && strings.HasSuffix(u.Path, "/")) {
			// A link to a section of the document itself, i.e. "#top",
			// resolved against the document's directory.
			return link
		}
		path = filepath.FromSlash(u.Path)
	case filepath.IsAbs(link):
		path, _, _ = strings.Cut(link, "#")
	default:
		return link
	}
	if path == "" {
		return link
	}
	// Slashes may stay as they are in a query, which keeps the path legible.
	escaped := strings.ReplaceAll(url.QueryEscape(filepath.ToSlash(filepath.Clean(path))), "%2F", "/")
	return strings.ReplaceAll(format, "{path}", escaped)
}

// AutobotOptions are the glamour options of Autobot's glow: tables sized
// from their content, and links to local files opened through
// GLOW_LOCAL_LINKS.
func AutobotOptions() []glamour.TermRendererOption {
	return []glamour.TermRendererOption{
		glamour.WithFittedTables(),
		glamour.WithLinkRewriter(LocalLinkRewriter()),
	}
}
