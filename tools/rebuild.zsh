#!/bin/zsh
# Run on an Apple silicon Mac with Command Line Tools, Python 3 and Node 20+.
set -euo pipefail
cd "$(dirname "$0")/.."
export PROJECT="$PWD"
mkdir -p work output src/build/mod
if [[ ! -x work/go/bin/go ]]; then
  curl -fsSL --max-time 300 https://dl.google.com/go/go1.27.5.darwin-arm64.tar.gz -o work/go.tgz || curl -fsSL --max-time 300 https://mirrors.aliyun.com/golang/go1.27.5.darwin-arm64.tar.gz -o work/go.tgz
  echo 'fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0  work/go.tgz' | shasum -a 256 -c -
  tar xzf work/go.tgz -C work
fi
export GOPATH="$PWD/work/gopath" GOCACHE="$PWD/work/gocache" GOTELEMETRY=off GOTOOLCHAIN=local GOMODCACHE="$PWD/work/modules"
export PATH="$PWD/work/go/bin:$PATH"
python3 tools/guide.py
python3 tools/win.py
node --test src/Tests/core.test.cjs
(
 cd src/Windows
 go mod download
 go mod verify
 go install github.com/tc-hib/go-winres@v0.3.3
 "$GOPATH/bin/go-winres" make --arch amd64
 go test -v .
 GOOS=windows GOARCH=amd64 go vet ./...
 GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w -H=windowsgui' -o "$PROJECT/work/对话接力.exe" .
)
export RELAY_STAGE="$(mktemp -d /private/tmp/relay-dmg-XXXXXX)"
zsh tools/mac.sh
hdiutil create -volname '对话接力 1.1.0' -srcfolder "$RELAY_STAGE" -fs HFS+ -format UDZO -ov 'output/对话接力-1.1.0-macOS.dmg'
hdiutil verify 'output/对话接力-1.1.0-macOS.dmg'
python3 tools/package.py "$RELAY_STAGE"
(cd output && shasum -a 256 -c SHA256.txt)
echo "Mac staging directory: $RELAY_STAGE"

