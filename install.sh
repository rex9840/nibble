#!/bin/sh
# Install Nibble for the current user on Linux. "./install.sh --autostart" also starts it at login.
set -eu
cd "$(dirname "$0")"
bin="$HOME/.local/bin"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
conf="${XDG_CONFIG_HOME:-$HOME/.config}"

mkdir -p "$bin" "$data/applications" "$data/icons/hicolor/256x256/apps"
go build -o "$bin/nibble" .
cp packaging/nibble.png "$data/icons/hicolor/256x256/apps/nibble.png"
cat > "$data/applications/nibble.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Nibble
Comment=Pixel desktop pet with a focus timer
Exec="$bin/nibble"
Icon=nibble
StartupWMClass=Nibble
Categories=Game;Utility;
DESKTOP
if [ "${1:-}" = "--autostart" ]; then
	mkdir -p "$conf/autostart"
	cp "$data/applications/nibble.desktop" "$conf/autostart/"
fi
echo "Installed $bin/nibble"
