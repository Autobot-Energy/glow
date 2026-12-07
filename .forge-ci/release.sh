#!/usr/bin/env bash
# The macOS arm64 release of the autobot branch, as forge CI builds it (forge-ci.json "release"; the same steps as the release job of
# .github/workflows/autobot.yml). It only builds: forge CI, outside this sandbox, moves the autobot-latest tag and uploads the files.
set -euo pipefail
sha=${FORGE_CI_SHA:-$(git rev-parse HEAD)}
version="autobot-$(date -u +%Y%m%d)-${sha::7}"
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath \
  -ldflags "-s -w -X main.Version=$version -X main.CommitSHA=$sha" -o dist/glow .
# Apple silicon runs only signed code: the binary must carry its ad-hoc signature (LC_CODE_SIGNATURE), which Go's linker writes.
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
cat > "$t/main.go" <<'GO'
package main

import (
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	f, err := macho.Open(os.Args[1])
	if err != nil || f.Cpu != macho.CpuArm64 || f.Type != macho.TypeExec {
		fmt.Println("not a darwin/arm64 executable:", err)
		os.Exit(1)
	}
	for _, l := range f.Loads {
		if binary.LittleEndian.Uint32(l.Raw()) == 0x1d {
			fmt.Println("darwin/arm64 executable, signed")
			return
		}
	}
	fmt.Println("no code signature")
	os.Exit(1)
}
GO
(cd "$t" && go mod init macho >/dev/null 2>&1 && go run . "$OLDPWD/dist/glow")
# The same build for this machine renders the sample docs.
go build -o "$t/glow" . && "$t/glow" -w 80 -s notty testdata/docs/tables.md </dev/null | head -12
cp LICENSE README.md dist/
tar -czf glow-darwin-arm64.tar.gz -C dist glow LICENSE README.md
sha256sum glow-darwin-arm64.tar.gz | tee glow-darwin-arm64.tar.gz.sha256
echo "built $version"
