#!/bin/sh
# Installs the AppImage built by build-appimage.sh for the current user:
# - copies it to ~/Applications/deej.AppImage (override with DEEJ_INSTALL_DIR)
# - adds an app menu entry and icon
# - starts deej automatically on login (XDG autostart). The first install enables it; later runs keep
#   your choice (e.g. autostart disabled or removed in your desktop's settings).
#   --autostart enables it explicitly, --no-autostart disables it (removes the entry)
# Run from the root deej directory. Re-run after rebuilding to update the installed copy.
set -e

ARCH="${ARCH:-$(uname -m)}"
ROOT="$(pwd)"
SOURCE="$ROOT/deej-$ARCH.AppImage"
INSTALL_DIR="${DEEJ_INSTALL_DIR:-$HOME/Applications}"
TARGET="$INSTALL_DIR/deej.AppImage"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
AUTOSTART_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/autostart"

AUTOSTART_ENTRY="$AUTOSTART_DIR/deej.desktop"

# keep (default): respect the existing autostart choice; enable/disable: set it explicitly
AUTOSTART_MODE=keep
case "$1" in
    --autostart) AUTOSTART_MODE=enable ;;
    --no-autostart) AUTOSTART_MODE=disable ;;
    "") ;;
    *)
        echo "Usage: $0 [--autostart | --no-autostart]"
        exit 1
        ;;
esac

if [ ! -f "$SOURCE" ]; then
    echo "Error: $SOURCE not found. Run pkg/deej/scripts/linux/build-appimage.sh first (from the root deej directory)."
    exit 1
fi

FIRST_INSTALL=0
[ -e "$TARGET" ] || FIRST_INSTALL=1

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

enable_autostart() {
    mkdir -p "$AUTOSTART_DIR"
    write_desktop_entry "$AUTOSTART_ENTRY"
    echo "Enabled autostart: $AUTOSTART_ENTRY"
}

case "$AUTOSTART_MODE" in
    enable)
        enable_autostart
        ;;
    disable)
        if [ -f "$AUTOSTART_ENTRY" ]; then
            rm -f "$AUTOSTART_ENTRY"
            echo "Disabled autostart (removed $AUTOSTART_ENTRY)"
        fi
        ;;
    keep)
        if [ -f "$AUTOSTART_ENTRY" ]; then
            if grep -Eqi '^(Hidden=true|X-GNOME-Autostart-enabled=false)' "$AUTOSTART_ENTRY"; then
                # disabled in the desktop's settings - keep it disabled, just point it at the installed copy
                sed -i "s#^Exec=.*#Exec=\"$TARGET\"#" "$AUTOSTART_ENTRY"
                echo "Autostart is disabled, leaving it that way (use --autostart to enable it)"
            else
                write_desktop_entry "$AUTOSTART_ENTRY"
                echo "Updated autostart entry: $AUTOSTART_ENTRY"
            fi
        elif [ "$FIRST_INSTALL" = 1 ]; then
            enable_autostart
        else
            echo "Autostart is off, leaving it that way (use --autostart to enable it)"
        fi
        ;;
esac

# refresh KDE's app menu cache, if available
command -v kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 >/dev/null 2>&1 || true

echo 'Done.'
