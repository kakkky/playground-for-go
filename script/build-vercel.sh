#!/bin/sh
# buildCommand for Vercel's Go preset (ref: vercel.json, https://vercel.com/docs/functions/runtimes/go).
# Prepares the Go toolchain for building user code and embeds it into the server, because the preset bundles only the server binary into the function.
# Vercel's build environment presets GOOS=linux and passes the output path via VERCEL_OUTPUT_FILE.
# Functions run on x86_64, so the server and toolchain target linux/amd64; user code still targets linux/arm64, which the toolchain cross-compiles.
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

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
curl -fsSL -o "$WORK/go.tar.gz" "https://go.dev/dl/$GO_TOOLCHAIN_VERSION.linux-amd64.tar.gz"
if command -v sha256sum >/dev/null; then
	echo "$GO_TOOLCHAIN_SHA256  $WORK/go.tar.gz" | sha256sum -c -
else
	echo "$GO_TOOLCHAIN_SHA256  $WORK/go.tar.gz" | shasum -a 256 -c -
fi

# Functions are limited to 250 MB uncompressed, so keep only what's needed to build the user's main package for linux/arm64
tar -xzf "$WORK/go.tar.gz" -C "$WORK"
GOROOT_OUT="$WORK/go"
find "$GOROOT_OUT/pkg/tool/linux_amd64" -type f ! -name compile ! -name link ! -name asm -delete
rm -rf "$GOROOT_OUT/bin/gofmt" "$GOROOT_OUT/api" "$GOROOT_OUT/doc" "$GOROOT_OUT/test" "$GOROOT_OUT/misc" "$GOROOT_OUT/lib" "$GOROOT_OUT/src/cmd"
find "$GOROOT_OUT/src" \( -name '*_test.go' -o -name testdata \) -prune -exec rm -rf {} +

# Without a prebuilt cache, the first build on every new function instance recompiles the standard library for linux/arm64
# The env must match what adapter/compiler sets, or the cache entries won't hit
# Vercel exports GOROOT for the Go selected from go.mod, which would make the bundled go run that version's compile
if [ "$(uname -s)/$(uname -m)" = Linux/x86_64 ]; then
	GOROOT="$GOROOT_OUT" GOOS=linux GOARCH=arm64 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOCACHE="$WORK/gocache" "$GOROOT_OUT/bin/go" build std
else
	echo "skipping the prebuilt build cache: the linux/amd64 toolchain can't run on $(uname -s)/$(uname -m)" >&2
	mkdir -p "$WORK/gocache"
fi
tar -czf driver/toolchain/toolchain.tar.gz -C "$WORK" go gocache
du -h driver/toolchain/toolchain.tar.gz

go build -tags vercel -trimpath -ldflags="-s -w" -o "${VERCEL_OUTPUT_FILE:-bin/server}" ./cmd/server
du -h "${VERCEL_OUTPUT_FILE:-bin/server}"
