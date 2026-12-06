#!/bin/sh
# Installs the AppImage built by build-appimage.sh for the current user:
# - copies it to ~/Applications/deej.AppImage (override with DEEJ_INSTALL_DIR)
# - adds an app menu entry and icon
# - starts deej automatically on login (XDG autostart; pass --no-autostart to skip, or to remove it)
# Run from the root deej directory. Re-run after rebuilding to update the installed copy.
set -e

ARCH="${ARCH:-$(uname -m)}"
ROOT="$(pwd)"
SOURCE="$ROOT/deej-$ARCH.AppImage"
INSTALL_DIR="${DEEJ_INSTALL_DIR:-$HOME/Applications}"
TARGET="$INSTALL_DIR/deej.AppImage"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
AUTOSTART_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/autostart"

AUTOSTART=1
[ "$1" = "--no-autostart" ] && AUTOSTART=0

if [ ! -f "$SOURCE" ]; then
    echo "Error: $SOURCE not found. Run pkg/deej/scripts/linux/build-appimage.sh first (from the root deej directory)."
    exit 1
fi

echo "Installing $TARGET..."
mkdir -p "$INSTALL_DIR"

# copy to a temp file and rename it into place, so a running copy isn't overwritten in place
cp "$SOURCE" "$TARGET.tmp"
chmod +x "$TARGET.tmp"
mv -f "$TARGET.tmp" "$TARGET"

mkdir -p "$DATA_HOME/icons/hicolor/256x256/apps" "$DATA_HOME/applications"
cp "$ROOT/pkg/deej/scripts/linux/appimage/deej.png" "$DATA_HOME/icons/hicolor/256x256/apps/deej.png"

write_desktop_entry() {
    sed "s#^Exec=.*#Exec=\"$TARGET\"#" "$ROOT/pkg/deej/scripts/linux/appimage/deej.desktop" > "$1"
}

write_desktop_entry "$DATA_HOME/applications/deej.desktop"
echo "Added app menu entry: $DATA_HOME/applications/deej.desktop"

if [ "$AUTOSTART" = 1 ]; then
    mkdir -p "$AUTOSTART_DIR"
    write_desktop_entry "$AUTOSTART_DIR/deej.desktop"
    echo "Enabled autostart: $AUTOSTART_DIR/deej.desktop"
elif [ -f "$AUTOSTART_DIR/deej.desktop" ]; then
    rm -f "$AUTOSTART_DIR/deej.desktop"
    echo "Removed autostart entry"
fi

# refresh KDE's app menu cache, if available
command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 >/dev/null 2>&1 || true

echo 'Done.'
