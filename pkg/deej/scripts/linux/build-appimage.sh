#!/bin/sh
# Builds a self-contained deej AppImage (deej-<arch>.AppImage) in the repository root.
# Run from the root deej directory. Requires go and appimagetool
# (in PATH, or pointed to by $APPIMAGETOOL; get it from https://github.com/AppImage/appimagetool/releases).
set -e

ARCH="${ARCH:-$(uname -m)}"
ROOT="$(pwd)"
APPIMAGE_SRC="$ROOT/pkg/deej/scripts/linux/appimage"
APPDIR="$ROOT/build/appimage/deej.AppDir"

if [ ! -d "$APPIMAGE_SRC" ]; then
    echo 'Error: run this script from the root deej directory.'
    exit 1
fi

TOOL="${APPIMAGETOOL:-$(command -v appimagetool || true)}"
if [ -z "$TOOL" ]; then
    echo 'Error: appimagetool not found. Put it in PATH or set APPIMAGETOOL=/path/to/appimagetool.'
    exit 1
fi

GIT_COMMIT=$(git rev-list -1 --abbrev-commit HEAD)
VERSION_TAG=$(git describe --tags --always)
BUILD_TYPE=release

echo "Building deej $VERSION_TAG ($GIT_COMMIT) for $ARCH..."
rm -rf "$APPDIR"
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/deej" \
    "$APPDIR/usr/share/applications" "$APPDIR/usr/share/icons/hicolor/256x256/apps"

# deej is pure go on linux, so build it fully static for maximum portability
CGO_ENABLED=0 go build -trimpath -o "$APPDIR/usr/bin/deej" \
    -ldflags "-s -w -X main.gitCommit=$GIT_COMMIT -X main.versionTag=$VERSION_TAG -X main.buildType=$BUILD_TYPE" \
    ./pkg/deej/cmd

cp "$APPIMAGE_SRC/AppRun" "$APPDIR/AppRun"
chmod +x "$APPDIR/AppRun"
cp "$APPIMAGE_SRC/config.default.yaml" "$APPDIR/usr/share/deej/config.default.yaml"
cp "$APPIMAGE_SRC/deej.desktop" "$APPDIR/deej.desktop"
cp "$APPIMAGE_SRC/deej.desktop" "$APPDIR/usr/share/applications/deej.desktop"
cp "$APPIMAGE_SRC/deej.png" "$APPDIR/deej.png"
cp "$APPIMAGE_SRC/deej.png" "$APPDIR/usr/share/icons/hicolor/256x256/apps/deej.png"
ln -sf deej.png "$APPDIR/.DirIcon"

OUTPUT="$ROOT/deej-$ARCH.AppImage"
echo "Packaging $OUTPUT..."

# build to a temp file and rename it into place, so a running copy of the old AppImage isn't overwritten in place
ARCH="$ARCH" VERSION="$VERSION_TAG" "$TOOL" --appimage-extract-and-run --no-appstream "$APPDIR" "$OUTPUT.tmp"
mv -f "$OUTPUT.tmp" "$OUTPUT"

echo 'Done.'
