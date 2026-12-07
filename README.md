# Glow

Render markdown on the CLI, with _pizzazz_!

<p align="center">
    <img src="https://stuff.charm.sh/glow/glow-banner-github.gif" alt="Glow Logo">
    <a href="https://github.com/charmbracelet/glow/releases"><img src="https://img.shields.io/github/release/charmbracelet/glow.svg" alt="Latest Release"></a>
    <a href="https://pkg.go.dev/github.com/charmbracelet/glow?tab=doc"><img src="https://godoc.org/github.com/golang/gddo?status.svg" alt="GoDoc"></a>
    <a href="https://github.com/charmbracelet/glow/actions"><img src="https://github.com/charmbracelet/glow/workflows/build/badge.svg" alt="Build Status"></a>
    <a href="https://goreportcard.com/report/github.com/charmbracelet/glow"><img src="https://goreportcard.com/badge/charmbracelet/glow" alt="Go ReportCard"></a>
</p>

<p align="center">
    <img src="https://github.com/user-attachments/assets/c2246366-f84b-4847-b431-32a61ca07b74" width="800" alt="Glow UI Demo">
</p>

## Autobot's glow

This is Autobot's fork, on the `autobot` branch: our Markdown viewer, in the
kit's colours. It keeps upstream's glow and adds, as small commits that rebase
on upstream's main (with [our glamour](https://github.com/Autobot-Energy/glamour/tree/autobot)):

- **Soft line breaks.** A paragraph's hard-wrapped source lines are one
  paragraph, wrapped once at the window's width (the pager re-wraps when the
  window does). Lines starting with `•`, `◦` or `▪` stay on their own line;
  lists, quotes, tables and code stay as they are.
- **Tables** are sized from their content and never split a word: a column is
  at least as wide as its longest word, and short columns stay on one line. A
  table too wide even then shows one block per row, `Header: value`.
- **Mermaid diagrams** are drawn: in Ghostty (kitty graphics) as an image that
  [mermaid-cli](https://github.com/mermaid-js/mermaid-cli) renders in the kit's
  dark colours, elsewhere as box text. `m` in the pager shows the source.
- **Links** are real (OSC 8) hyperlinks: web links as they are, local files
  as `partner://show?path=/absolute/path`, which the partner's Mac opens.
- **Auto-reload.** The pager re-renders when the file changes and stays where
  you were reading.

Install it on a Mac with Apple silicon (into `~/.local/bin`, with mermaid-cli
from npm if it's missing):

```bash
curl -fsSL https://raw.githubusercontent.com/Autobot-Energy/glow/autobot/install.sh | sh
```

Then read a document with `glow -t FILE.md` (the pager), or print it with
`glow FILE.md`. `testdata/docs` has a document for each of the above.

| Setting | What it does |
|---|---|
| `GLOW_MMDC` | the mermaid-cli command, default `mmdc` |
| `GLOW_LOCAL_LINKS` | the address a local file's link opens, default `partner://show?path={path}`; `file` for `file://` |
| `GLOW_HYPERLINKS` | `1` or `0` forces hyperlinks on or off, e.g. over ssh |
| `GLOW_IMAGE_PROTOCOL` | `kitty`, `sixel` or `none`, if detection gets it wrong |

The release, `autobot-latest`, is built by the `autobot` workflow on every
push to the branch. To update the branch from upstream:
`git fetch upstream && git rebase upstream/main autobot`.

## What is it?

Glow is a terminal based markdown reader designed from the ground up to bring
out the beauty—and power—of the CLI.

Use it to discover markdown files, read documentation directly on the command
line. Glow will find local markdown files in subdirectories or a local
Git repository.

## Installation

### Package Manager

```bash
# macOS or Linux
brew install glow
```

```bash
# macOS (with MacPorts)
sudo port install glow
```

```bash
# Arch Linux (btw)
pacman -S glow
```

```bash
# Void Linux
xbps-install -S glow
```

```bash
# Nix shell
nix-shell -p glow --command glow
```

```bash
# FreeBSD
pkg install glow
```

```bash
# Solus
eopkg install glow
```

```bash
# Windows (with Chocolatey, Scoop, or Winget)
choco install glow
scoop install glow
winget install charmbracelet.glow
```

```bash
# Android (with termux)
pkg install glow
```

```bash
# Ubuntu (Snapcraft)
sudo snap install glow
```

```bash
# Debian/Ubuntu
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://repo.charm.sh/apt/gpg.key | sudo gpg --dearmor -o /etc/apt/keyrings/charm.gpg
echo "deb [signed-by=/etc/apt/keyrings/charm.gpg] https://repo.charm.sh/apt/ * *" | sudo tee /etc/apt/sources.list.d/charm.list
sudo apt update && sudo apt install glow
```

```bash
# Fedora/RHEL
echo '[charm]
name=Charm
baseurl=https://repo.charm.sh/yum/
enabled=1
gpgcheck=1
gpgkey=https://repo.charm.sh/yum/gpg.key' | sudo tee /etc/yum.repos.d/charm.repo
sudo yum install glow
```

Or download a binary from the [releases][releases] page. MacOS, Linux, Windows,
FreeBSD and OpenBSD binaries are available, as well as Debian, RPM, and Alpine
packages. ARM builds are also available for macOS, Linux, FreeBSD and OpenBSD.

### Go

Or just install it with `go`:

```bash
go install charm.land/glow/v3@latest
```

### Build (requires Go 1.21+)

```bash
git clone https://github.com/charmbracelet/glow.git
cd glow
go build
```

[releases]: https://github.com/charmbracelet/glow/releases

## The TUI

Simply run `glow` without arguments to start the textual user interface and
browse local. Glow will find local markdown files in the
current directory and below or, if you’re in a Git repository, Glow will search
the repo.

Markdown files can be read with Glow's high-performance pager. Most of the
keystrokes you know from `less` are the same, but you can press `?` to list
the hotkeys.

## The CLI

In addition to a TUI, Glow has a CLI for working with Markdown. To format a
document use a markdown source as the primary argument:

```bash
# Read from file
glow README.md

# Read from stdin
echo "[Glow](https://github.com/charmbracelet/glow)" | glow -

# Fetch README from GitHub / GitLab
glow github.com/charmbracelet/glow

# Fetch markdown from HTTP
glow https://host.tld/file.md
```

### Word Wrapping

The `-w` flag lets you set a maximum width at which the output will be wrapped:

```bash
glow -w 60
```

### Paging

CLI output can be displayed in your preferred pager with the `-p` flag. This defaults
to the ANSI-aware `less -r` if `$PAGER` is not explicitly set.

### Images

If your terminal supports the kitty graphics protocol (e.g. kitty, Ghostty,
WezTerm) or sixel, images in the document are rendered right in the terminal:

```bash
glow README.md
```

Support is detected automatically, both in the CLI and in the TUI pager, where
images scroll with the text. Images can be turned off with the `--images=false`
flag, or forced with the `GLOW_IMAGE_PROTOCOL` environment variable (`auto`,
`kitty`, `sixel`, or `none`).

Large images are automatically downscaled to what the terminal can actually
display before being transmitted, so even huge photos render quickly. Their
size can also be limited with `--image-max-rows` (default 20 terminal rows, 0
for no limit), or the `imageMaxRows` config key.

Images referenced by an `http(s)` URL are not loaded by default: fetching them
would reveal your IP address to the image's host, much like a tracking pixel
would. Instead, the URL is rendered as a link followed by a note saying the
image wasn't loaded. Set `loadRemoteImages: true` in your config (or
`GLOW_LOAD_REMOTE_IMAGES=true`) to fetch and render them. In the TUI the
document's text appears right away, and a spinner in the status bar spins while
the remote images are being fetched.

### Styles

You can choose a style with the `-s` flag. When no flag is provided `glow` tries
to detect your terminal's current background color and automatically picks
either the `dark` or the `light` style for you.

```bash
glow -s [dark|light]
```

Alternatively you can also supply a custom JSON stylesheet:

```bash
glow -s mystyle.json
```

For additional usage details see:

```bash
glow --help
```

Check out the [Glamour Style Section](https://github.com/charmbracelet/glamour/blob/master/styles/gallery/README.md)
to find more styles. Or [make your own](https://github.com/charmbracelet/glamour/tree/master/styles)!

## The Config File

If you find yourself supplying the same flags to `glow` all the time, it's
probably a good idea to create a config file. Run `glow config`, which will open
it in your favorite $EDITOR. Alternatively you can manually put a file named
`glow.yml` in the default config path of you platform. If you're not sure where
that is, please refer to `glow --help`.

Here's an example config:

```yaml
# style name or JSON path (default "auto")
style: "light"
# mouse wheel support (TUI-mode only)
mouse: true
# use pager to display markdown
pager: true
# at which column should we word wrap?
width: 80
# show all files, including hidden and ignored.
all: false
# show line numbers (TUI-mode only)
showLineNumbers: false
# preserve newlines in the output
preserveNewLines: false
# render images when the terminal supports it (kitty or sixel graphics)
images: true
# maximum number of terminal rows an image may occupy (0 for no limit)
imageMaxRows: 20
# load images referenced by http(s) URLs, disabled to avoid leaking your IP
loadRemoteImages: false
```

## Contributing

See [contributing][contribute].

[contribute]: https://github.com/charmbracelet/glow/contribute

## Feedback

We’d love to hear your thoughts on this project. Feel free to drop us a note!

- [Twitter](https://twitter.com/charmcli)
- [The Fediverse](https://mastodon.social/@charmcli)
- [Discord](https://charm.sh/chat)

## License

[MIT](https://github.com/charmbracelet/glow/raw/master/LICENSE)

---

Part of [Charm](https://charm.sh).

<a href="https://charm.sh/"><img alt="The Charm logo" src="https://stuff.charm.sh/charm-badge.jpg" width="400"></a>

Charm热爱开源 • Charm loves open source
