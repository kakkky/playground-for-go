#!/bin/sh
# buildCommand for Vercel's Go preset (ref: vercel.json).
# Builds the server and prepares the Go toolchain for building user code in toolchain/, which is bundled into the function via includeFiles.
# Vercel's build environment presets GOOS=linux and a GOARCH matching the architecture in vercel.json, and passes the output path via VERCEL_OUTPUT_FILE.
set -eu

GO_TOOLCHAIN_VERSION=go1.27.5
# ref: https://go.dev/dl/?mode=json&include=all
GO_TOOLCHAIN_SHA256=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb

cd "$(dirname "$0")/.."
export GOOS="${GOOS:-linux}" GOARCH="${GOARCH:-arm64}" CGO_ENABLED=0
if [ "$GOARCH" != arm64 ]; then
	echo "GOARCH=$GOARCH is not supported: only the linux/arm64 toolchain checksum is pinned" >&2
	exit 1
fi

go build -trimpath -ldflags="-s -w" -o "${VERCEL_OUTPUT_FILE:-bin/server}" ./cmd/server

TARBALL="$(mktemp)"
trap 'rm -f "$TARBALL"' EXIT
curl -fsSL -o "$TARBALL" "https://go.dev/dl/$GO_TOOLCHAIN_VERSION.linux-arm64.tar.gz"
if command -v sha256sum >/dev/null; then
	echo "$GO_TOOLCHAIN_SHA256  $TARBALL" | sha256sum -c -
else
	echo "$GO_TOOLCHAIN_SHA256  $TARBALL" | shasum -a 256 -c -
fi

# Functions are limited to 250 MB uncompressed, so keep only what's needed to build the user's main package for linux/arm64
rm -rf toolchain
mkdir -p toolchain
tar -xzf "$TARBALL" -C toolchain
GOROOT_OUT=toolchain/go
find "$GOROOT_OUT/pkg/tool/linux_arm64" -type f ! -name compile ! -name link ! -name asm -delete
rm -rf "$GOROOT_OUT/bin/gofmt" "$GOROOT_OUT/api" "$GOROOT_OUT/doc" "$GOROOT_OUT/test" "$GOROOT_OUT/misc" "$GOROOT_OUT/lib" "$GOROOT_OUT/src/cmd"
find "$GOROOT_OUT/src" \( -name '*_test.go' -o -name testdata \) -prune -exec rm -rf {} +
du -sh toolchain
