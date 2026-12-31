#!/usr/bin/env bash
# Builds and ad-hoc signs TWO SEPARATE single-arch macOS ports on macOS (never universal):
#   1. Howie-Studio-v<VERSION>-macOS-AppleSilicon-arm64.zip (arm64-only)
#   2. Howie-Studio-v<VERSION>-macOS-Intel-amd64.zip        (x86_64-only)
set -euo pipefail

VERSION="${1:-2.1.0}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist-macos"
STAGE="$DIST/_stage"

rm -rf "$DIST"
mkdir -p "$STAGE"

export CGO_ENABLED=0
LDFLAGS="-s -w"

build_mac_port() {
	local GOARCH_NAME="$1"    # arm64 | amd64
	local CLANG_ARCH="$2"     # arm64 | x86_64
	local FOLDER_LABEL="$3"   # "Howie Studio for Mac (Apple Silicon)" | "Howie Studio for Mac (Intel)"
	local ZIP_SUFFIX="$4"     # AppleSilicon-arm64 | Intel-amd64

	echo "==> Building macOS ${ZIP_SUFFIX} (single-arch ${CLANG_ARCH}, no universal binary)"
	local OUT_DIR="$STAGE/${GOARCH_NAME}/${FOLDER_LABEL}"
	local APP_DIR="$OUT_DIR/Howie Studio.app"
	mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Resources"

	# 1. Native Objective-C Cocoa + CoreAudio frontend shell (single-arch)
	clang -arch "$CLANG_ARCH" -O2 -Wall -Wextra -fobjc-arc \
		-mmacosx-version-min=13.0 \
		-framework Cocoa \
		-framework AudioToolbox \
		-framework CoreAudio \
		-framework CoreGraphics \
		"$ROOT/packaging/macos/front.m" \
		-o "$APP_DIR/Contents/MacOS/Howie-Studio"
	chmod 755 "$APP_DIR/Contents/MacOS/Howie-Studio"

	# 2. Pure-Go Howie Studio DAW engine (single-arch)
	GOOS=darwin GOARCH="$GOARCH_NAME" go build -trimpath -ldflags="$LDFLAGS" \
		-o "$APP_DIR/Contents/Resources/studio" "$ROOT"
	chmod 755 "$APP_DIR/Contents/Resources/studio"

	# 3. Bundle metadata, Widemouth Howie icon, and docs
	cp "$ROOT/packaging/macos/Info.plist" "$APP_DIR/Contents/Info.plist"
	printf 'APPL????' > "$APP_DIR/Contents/PkgInfo"
	cp "$ROOT/packaging/macos/AppIcon.icns" "$APP_DIR/Contents/Resources/AppIcon.icns"
	cp "$ROOT/Font licence.txt" "$APP_DIR/Contents/Resources/Font licence.txt"
	cp "$ROOT/packaging/macos/how to open it.txt" "$OUT_DIR/how to open it.txt"

	# 4. Assert strictly single-arch Mach-O on BOTH binaries (never universal!)
	local FRONT_ARCHS STUDIO_ARCHS
	FRONT_ARCHS="$(lipo -archs "$APP_DIR/Contents/MacOS/Howie-Studio")"
	STUDIO_ARCHS="$(lipo -archs "$APP_DIR/Contents/Resources/studio")"
	if [[ "$FRONT_ARCHS" != "$CLANG_ARCH" ]]; then
		echo "ERROR: front binary archs='$FRONT_ARCHS', want '$CLANG_ARCH'" >&2
		exit 1
	fi
	if [[ "$STUDIO_ARCHS" != "$CLANG_ARCH" ]]; then
		echo "ERROR: studio binary archs='$STUDIO_ARCHS', want '$CLANG_ARCH'" >&2
		exit 1
	fi

	# 5. Ad-hoc sign the full .app bundle cleanly (generates Contents/_CodeSignature/CodeResources)
	codesign --force --deep --sign - "$APP_DIR"
	codesign --verify --deep --strict --verbose=2 "$APP_DIR"

	# 6. Smoke-test native host arch binary if matching runner
	if [[ "$(uname -m)" == "$CLANG_ARCH" ]]; then
		"$APP_DIR/Contents/Resources/studio" --version
	fi

	# 7. Archive with ditto to preserve macOS bundle permissions & code signature metadata
	ditto -c -k --sequesterRsrc --keepParent \
		"$OUT_DIR" \
		"$DIST/Howie-Studio-v${VERSION}-macOS-${ZIP_SUFFIX}.zip"
}

build_mac_port "arm64" "arm64"  "Howie Studio for Mac (Apple Silicon)" "AppleSilicon-arm64"
build_mac_port "amd64" "x86_64" "Howie Studio for Mac (Intel)"         "Intel-amd64"

rm -rf "$STAGE"
echo "==> Done! Separate macOS ports in $DIST:"
ls -lh "$DIST"
