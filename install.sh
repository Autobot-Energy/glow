#!/bin/sh
# Install Autobot's glow on a Mac with Apple silicon:
#   curl -fsSL https://raw.githubusercontent.com/Autobot-Energy/glow/autobot/install.sh | sh
# It puts glow in ~/.local/bin (GLOW_BIN to change it) from the autobot-latest
# release, and mermaid-cli (mmdc, for diagrams as images) with npm when npm is
# there and mmdc isn't (GLOW_NO_MMDC=1 to skip).
set -eu

repo=Autobot-Energy/glow
url="https://github.com/$repo/releases/download/autobot-latest/glow-darwin-arm64.tar.gz"
bin="${GLOW_BIN:-$HOME/.local/bin}"

if [ "$(uname -s)/$(uname -m)" != "Darwin/arm64" ]; then
	echo "install.sh: this release is for macOS on Apple silicon; elsewhere: go install from the autobot branch" >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
echo "Downloading $url"
curl -fsSL "$url" -o "$tmp/glow.tar.gz"
curl -fsSL "$url.sha256" -o "$tmp/glow.tar.gz.sha256"
want=$(cut -d' ' -f1 < "$tmp/glow.tar.gz.sha256")
got=$(shasum -a 256 "$tmp/glow.tar.gz" | cut -d' ' -f1)
if [ "$want" != "$got" ]; then
	echo "install.sh: checksum mismatch ($got, want $want)" >&2
	exit 1
fi
tar -xzf "$tmp/glow.tar.gz" -C "$tmp" glow
mkdir -p "$bin"
mv -f "$tmp/glow" "$bin/glow"
chmod 755 "$bin/glow"
echo "Installed $("$bin/glow" --version) to $bin/glow"

case ":$PATH:" in
*":$bin:"*) ;;
*) echo "Add $bin to your PATH, e.g.: echo 'export PATH=\"$bin:\$PATH\"' >> ~/.zshrc" ;;
esac
first=$(command -v glow || true)
if [ -n "$first" ] && [ "$first" != "$bin/glow" ]; then
	echo "Note: $first comes first in your PATH; put $bin before it."
fi

if [ -z "${GLOW_NO_MMDC:-}" ] && ! command -v mmdc > /dev/null 2>&1; then
	if command -v npm > /dev/null 2>&1; then
		echo "Installing mermaid-cli (mmdc) for diagrams as images: npm i -g @mermaid-js/mermaid-cli"
		npm i -g @mermaid-js/mermaid-cli || echo "mermaid-cli didn't install; diagrams show as box text."
	else
		echo "No npm: diagrams show as box text. For images: npm i -g @mermaid-js/mermaid-cli"
	fi
fi
