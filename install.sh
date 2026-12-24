#!/bin/sh
# Install Nibble for the current user on Linux (x86-64). No root needed.
#   curl -fsSL https://raw.githubusercontent.com/rex9840/nibble/main/install.sh | sh
# Options: --autostart (also start at login), --uninstall (your pet's save is kept).
# Inside a copy of the source with Go installed, it builds that copy instead.
set -eu

main() {
	bin="$HOME/.local/bin"
	data="${XDG_DATA_HOME:-$HOME/.local/share}"
	conf="${XDG_CONFIG_HOME:-$HOME/.config}"
	entry="$data/applications/nibble.desktop"
	icon="$data/icons/hicolor/256x256/apps/nibble.png"
	login="$conf/autostart/nibble.desktop"
	autostart=""
	for arg in "$@"; do
		case "$arg" in
		--autostart) autostart=yes ;;
		--uninstall)
			rm -f "$bin/nibble" "$entry" "$icon" "$login"
			echo "Removed Nibble. Your pet is still saved in $conf/nibble"
			return
			;;
		*) echo "unknown option: $arg" >&2 && return 1 ;;
		esac
	done
	if [ "$(uname -s)" != Linux ]; then
		echo "This script is for Linux. See the README for other systems." >&2
		return 1
	fi

	if [ -f "$0" ]; then cd "$(dirname "$0")"; fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	if [ -z "${NIBBLE_BASE:-}" ] && command -v go >/dev/null && grep -qx 'module nibble' go.mod 2>/dev/null; then
		go build -o "$tmp/nibble-linux-amd64" .
		cp packaging/nibble.png "$tmp/"
	else
		if [ "$(uname -m)" != x86_64 ]; then
			echo "No download for $(uname -m) yet. Build from source: see the README." >&2
			return 1
		fi
		base="${NIBBLE_BASE:-https://github.com/rex9840/nibble/releases/latest/download}"
		for f in nibble-linux-amd64 nibble.png SHA256SUMS; do
			curl -fsSL "$base/$f" -o "$tmp/$f"
		done
		for f in nibble-linux-amd64 nibble.png; do
			(cd "$tmp" && grep " $f\$" SHA256SUMS | sha256sum -c --quiet -)
		done
	fi

	mkdir -p "$bin" "$(dirname "$entry")" "$(dirname "$icon")"
	install -m 755 "$tmp/nibble-linux-amd64" "$bin/nibble"
	install -m 644 "$tmp/nibble.png" "$icon"
	cat >"$entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Nibble
Comment=Pixel desktop pet with a focus timer
Exec="$bin/nibble"
Icon=nibble
StartupWMClass=Nibble
Categories=Game;Utility;
DESKTOP
	if [ -n "$autostart" ]; then
		mkdir -p "$(dirname "$login")"
		cp "$entry" "$login"
	fi
	echo "Installed $bin/nibble. Start it from your app menu."
}

main "$@"
