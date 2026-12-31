#!/usr/bin/env bash
# Builds and packages Linux (amd64 .tar.gz + .deb) and Windows (amd64 GUI .zip).
# On macOS hosts, also delegates separate ARM64 & Intel builds to scripts/package_macos.sh.
set -euo pipefail

VERSION="${1:-2.1.0}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
STAGE="$DIST/_stage"

rm -rf "$DIST"
mkdir -p "$STAGE"

export CGO_ENABLED=0
LDFLAGS="-s -w"

echo "==> Building Howie Studio v${VERSION} (Linux & Windows ports)..."

# ---------------------------------------------------------------------------
# 1. Linux x86_64 (linux/amd64) — portable .tar.gz + Debian .deb
# ---------------------------------------------------------------------------
echo "==> [Linux] x86_64 (.tar.gz + .deb)"
LIN_DIR="$STAGE/linux-amd64/Howie-Studio"
mkdir -p "$LIN_DIR"
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o "$LIN_DIR/Howie-Studio" "$ROOT"
chmod 755 "$LIN_DIR/Howie-Studio"
cp "$ROOT/packaging/linux/Read me.txt" "$LIN_DIR/Read me.txt"
cp "$ROOT/Font licence.txt" "$LIN_DIR/Font licence.txt"
tar --owner=0 --group=0 -czf "$DIST/Howie-Studio-v${VERSION}-Linux-amd64.tar.gz" -C "$STAGE/linux-amd64" "Howie-Studio"

if command -v dpkg-deb >/dev/null 2>&1; then
	DEB_ROOT="$STAGE/deb"
	mkdir -p \
		"$DEB_ROOT/DEBIAN" \
		"$DEB_ROOT/usr/bin" \
		"$DEB_ROOT/usr/share/applications" \
		"$DEB_ROOT/usr/share/mime/packages" \
		"$DEB_ROOT/usr/share/icons/hicolor/192x192/apps" \
		"$DEB_ROOT/usr/share/icons/hicolor/512x512/apps" \
		"$DEB_ROOT/usr/share/doc/howiestudio"
	cp "$LIN_DIR/Howie-Studio" "$DEB_ROOT/usr/bin/howiestudio"
	cp "$ROOT/packaging/linux/howiestudio.desktop" "$DEB_ROOT/usr/share/applications/howiestudio.desktop"
	cp "$ROOT/packaging/linux/howiestudio.xml" "$DEB_ROOT/usr/share/mime/packages/howiestudio.xml"
	cp "$ROOT/packaging/linux/icon-192.png" "$DEB_ROOT/usr/share/icons/hicolor/192x192/apps/howiestudio.png"
	cp "$ROOT/packaging/linux/icon-512.png" "$DEB_ROOT/usr/share/icons/hicolor/512x512/apps/howiestudio.png"
	cp "$ROOT/Font licence.txt" "$DEB_ROOT/usr/share/doc/howiestudio/font-licence.txt"
	cat > "$DEB_ROOT/DEBIAN/control" <<EOF
Package: howiestudio
Version: ${VERSION}
Section: sound
Priority: optional
Architecture: amd64
Maintainer: Howie Studio <hello@howiestudio.local>
Description: Howie Studio Digital Audio Workstation
 Pure-Go cross-platform DAW (Widemouth Howie Edition).
EOF
	chmod 755 "$DEB_ROOT/DEBIAN"
	dpkg-deb --build --root-owner-group "$DEB_ROOT" "$DIST/Howie-Studio-v${VERSION}-Linux-amd64.deb" >/dev/null
fi

# ---------------------------------------------------------------------------
# 2. Windows x86_64 (windows/amd64) — portable GUI .zip (no console window)
# ---------------------------------------------------------------------------
echo "==> [Windows] x86_64 (GUI .exe portable .zip)"
WIN_DIR="$STAGE/windows-amd64/Howie-Studio"
mkdir -p "$WIN_DIR"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS -H=windowsgui" -o "$WIN_DIR/Howie-Studio.exe" "$ROOT"
cp "$ROOT/packaging/windows/howiestudio.ico" "$WIN_DIR/howiestudio.ico"
cp "$ROOT/packaging/windows/Read me.txt" "$WIN_DIR/Read me.txt"
cp "$ROOT/Font licence.txt" "$WIN_DIR/Font licence.txt"
(cd "$STAGE/windows-amd64" && zip -qr "$DIST/Howie-Studio-v${VERSION}-Windows-amd64.zip" "Howie-Studio")

# ---------------------------------------------------------------------------
# 3. macOS (separate Apple Silicon arm64 & Intel amd64) when running on macOS
# ---------------------------------------------------------------------------
if [[ "$(uname -s)" == "Darwin" ]]; then
	"$ROOT/scripts/package_macos.sh" "$VERSION"
	cp "$ROOT/dist-macos/"Howie-Studio-*.zip "$DIST/"
fi

# Clean staging folder and emit SHA-256 checksums
rm -rf "$STAGE"
(cd "$DIST" && sha256sum Howie-Studio-* > SHA256SUMS.txt)

echo "==> Done! Artifacts in $DIST:"
ls -lh "$DIST"
