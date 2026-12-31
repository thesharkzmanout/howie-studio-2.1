#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-2.1.0}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
STAGE="$DIST/_stage"

rm -rf "$DIST"
mkdir -p "$STAGE"

export CGO_ENABLED=0
LDFLAGS="-s -w"

echo "==> Building Howie Studio v${VERSION} (4 separate native ports: no universal Mach-O)..."

# ---------------------------------------------------------------------------
# 1. macOS Apple Silicon (darwin/arm64) — standalone .app bundle
# ---------------------------------------------------------------------------
echo "==> [1/4] macOS Apple Silicon (darwin/arm64)"
MAC_ARM="$STAGE/mac-arm64/Howie Studio for Mac (Apple Silicon)"
mkdir -p "$MAC_ARM/Howie Studio.app/Contents/MacOS" "$MAC_ARM/Howie Studio.app/Contents/Resources"
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="$LDFLAGS" -o "$MAC_ARM/Howie Studio.app/Contents/MacOS/Howie-Studio" "$ROOT"
chmod +x "$MAC_ARM/Howie Studio.app/Contents/MacOS/Howie-Studio"
cp "$ROOT/packaging/macos/Info.plist" "$MAC_ARM/Howie Studio.app/Contents/Info.plist"
printf 'APPL????' > "$MAC_ARM/Howie Studio.app/Contents/PkgInfo"
cp "$ROOT/packaging/macos/AppIcon.icns" "$MAC_ARM/Howie Studio.app/Contents/Resources/AppIcon.icns"
cp "$ROOT/Font licence.txt" "$MAC_ARM/Howie Studio.app/Contents/Resources/Font licence.txt"
cp "$ROOT/packaging/macos/how to open it.txt" "$MAC_ARM/how to open it.txt"
(cd "$STAGE/mac-arm64" && zip -qr "$DIST/Howie-Studio-v${VERSION}-macOS-AppleSilicon-arm64.zip" "Howie Studio for Mac (Apple Silicon)")

# ---------------------------------------------------------------------------
# 2. macOS Intel (darwin/amd64) — standalone .app bundle
# ---------------------------------------------------------------------------
echo "==> [2/4] macOS Intel (darwin/amd64)"
MAC_INTEL="$STAGE/mac-amd64/Howie Studio for Mac (Intel)"
mkdir -p "$MAC_INTEL/Howie Studio.app/Contents/MacOS" "$MAC_INTEL/Howie Studio.app/Contents/Resources"
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o "$MAC_INTEL/Howie Studio.app/Contents/MacOS/Howie-Studio" "$ROOT"
chmod +x "$MAC_INTEL/Howie Studio.app/Contents/MacOS/Howie-Studio"
cp "$ROOT/packaging/macos/Info.plist" "$MAC_INTEL/Howie Studio.app/Contents/Info.plist"
printf 'APPL????' > "$MAC_INTEL/Howie Studio.app/Contents/PkgInfo"
cp "$ROOT/packaging/macos/AppIcon.icns" "$MAC_INTEL/Howie Studio.app/Contents/Resources/AppIcon.icns"
cp "$ROOT/Font licence.txt" "$MAC_INTEL/Howie Studio.app/Contents/Resources/Font licence.txt"
cp "$ROOT/packaging/macos/how to open it.txt" "$MAC_INTEL/how to open it.txt"
(cd "$STAGE/mac-amd64" && zip -qr "$DIST/Howie-Studio-v${VERSION}-macOS-Intel-amd64.zip" "Howie Studio for Mac (Intel)")

# ---------------------------------------------------------------------------
# 3. Linux x86_64 (linux/amd64) — portable .tar.gz + Debian .deb
# ---------------------------------------------------------------------------
echo "==> [3/4] Linux x86_64 (linux/amd64 .tar.gz + .deb)"
LIN_DIR="$STAGE/linux-amd64/Howie-Studio"
mkdir -p "$LIN_DIR"
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o "$LIN_DIR/Howie-Studio" "$ROOT"
chmod +x "$LIN_DIR/Howie-Studio"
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
# 4. Windows x86_64 (windows/amd64) — portable .zip
# ---------------------------------------------------------------------------
echo "==> [4/4] Windows x86_64 (windows/amd64)"
WIN_DIR="$STAGE/windows-amd64/Howie-Studio"
mkdir -p "$WIN_DIR"
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o "$WIN_DIR/Howie-Studio.exe" "$ROOT"
cp "$ROOT/packaging/windows/howiestudio.ico" "$WIN_DIR/howiestudio.ico"
cp "$ROOT/packaging/windows/Read me.txt" "$WIN_DIR/Read me.txt"
cp "$ROOT/Font licence.txt" "$WIN_DIR/Font licence.txt"
(cd "$STAGE/windows-amd64" && zip -qr "$DIST/Howie-Studio-v${VERSION}-Windows-amd64.zip" "Howie-Studio")

# Verify macOS builds are strictly single-arch (never universal Mach-O)
if command -v file >/dev/null 2>&1; then
	ARM_INFO="$(file "$MAC_ARM/Howie Studio.app/Contents/MacOS/Howie-Studio")"
	INTEL_INFO="$(file "$MAC_INTEL/Howie Studio.app/Contents/MacOS/Howie-Studio")"
	echo "$ARM_INFO" | grep -q "Mach-O 64-bit arm64" || { echo "ERROR: unexpected ARM64 Mach-O: $ARM_INFO" >&2; exit 1; }
	echo "$ARM_INFO" | grep -qi "universal" && { echo "ERROR: ARM64 build must not be universal" >&2; exit 1; }
	echo "$INTEL_INFO" | grep -q "Mach-O 64-bit x86_64" || { echo "ERROR: unexpected Intel Mach-O: $INTEL_INFO" >&2; exit 1; }
	echo "$INTEL_INFO" | grep -qi "universal" && { echo "ERROR: Intel build must not be universal" >&2; exit 1; }
fi

# Clean staging folder and emit SHA-256 checksums
rm -rf "$STAGE"
(cd "$DIST" && sha256sum Howie-Studio-* > SHA256SUMS.txt)

echo "==> Done! Artifacts in $DIST:"
ls -lh "$DIST"
