#!/usr/bin/env bash
set -euo pipefail

# Build script for sockroute
# Usage: ./build/build.sh [linux|windows|all]

PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
MODULE="sockroute"
BINARY="sockroute"
CMD_PATH="./cmd/sockroute"
DIST_DIR="${PROJECT_ROOT}/dist"

VERSION="${VERSION:-$(git -C "$PROJECT_ROOT" describe --tags --always --dirty 2>/dev/null || echo "dev")}"
LDFLAGS="-s -w -X main.version=${VERSION}"

build() {
    local os="$1"
    local arch="${2:-amd64}"
    local output="${DIST_DIR}/${BINARY}-${os}-${arch}"

    if [ "$os" = "windows" ]; then
        output="${output}.exe"
    fi

    echo "Building ${os}/${arch} -> $(basename "$output")"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
        go build -ldflags "$LDFLAGS" -o "$output" "$CMD_PATH"

    echo "  OK: $(du -h "$output" | cut -f1) $(basename "$output")"
}

mkdir -p "$DIST_DIR"
cd "$PROJECT_ROOT"

TARGET="${1:-$(go env GOOS)}"

case "$TARGET" in
    linux)
        build linux amd64
        ;;
    windows)
        build windows amd64
        ;;
    all)
        build linux amd64
        build windows amd64
        ;;
    *)
        echo "Usage: $0 [linux|windows|all]" >&2
        echo "  Default: build for current platform" >&2
        exit 1
        ;;
esac

echo "Done. Binaries in ${DIST_DIR}/"
