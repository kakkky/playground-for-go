#!/bin/sh
# buildCommand for Vercel's Go preset (ref: vercel.json).
# Builds the server and prepares the Go toolchain for building user code in toolchain/, which is bundled into the function via includeFiles.
# Vercel's build environment presets GOOS=linux and passes the output path via VERCEL_OUTPUT_FILE.
# vercel.json can't choose the function architecture, so the server and toolchain target the x86_64 functions run on.
# User code still targets linux/arm64, which the amd64 toolchain cross-compiles.
set -eu

GO_TOOLCHAIN_VERSION=go1.27.5
# ref: https://go.dev/dl/?mode=json&include=all
GO_TOOLCHAIN_SHA256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91

cd "$(dirname "$0")/.."
export GOOS="${GOOS:-linux}" GOARCH="${GOARCH:-amd64}" CGO_ENABLED=0
if [ "$GOARCH" != amd64 ]; then
	echo "GOARCH=$GOARCH is not supported: only the linux/amd64 toolchain checksum is pinned" >&2
	exit 1
fi

go build -trimpath -ldflags="-s -w" -o "${VERCEL_OUTPUT_FILE:-bin/server}" ./cmd/server

TARBALL="$(mktemp)"
trap 'rm -f "$TARBALL"' EXIT
curl -fsSL -o "$TARBALL" "https://go.dev/dl/$GO_TOOLCHAIN_VERSION.linux-amd64.tar.gz"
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
find "$GOROOT_OUT/pkg/tool/linux_amd64" -type f ! -name compile ! -name link ! -name asm -delete
rm -rf "$GOROOT_OUT/bin/gofmt" "$GOROOT_OUT/api" "$GOROOT_OUT/doc" "$GOROOT_OUT/test" "$GOROOT_OUT/misc" "$GOROOT_OUT/lib" "$GOROOT_OUT/src/cmd"
find "$GOROOT_OUT/src" \( -name '*_test.go' -o -name testdata \) -prune -exec rm -rf {} +
du -sh toolchain
