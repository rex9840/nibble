#!/bin/sh
# Install Nibble for the current user on Linux (x86-64) or macOS. No root needed.
#   curl -fsSL https://raw.githubusercontent.com/rex9840/nibble/main/install.sh | sh
# Options: --autostart (also start at login, Linux only), --uninstall (your pet's save is kept).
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
	os=$(uname -s)
	case "$os-$(uname -m)" in
	Linux-x86_64) asset=nibble-linux-amd64 extra=nibble.png ;;
	Darwin-arm64) asset=nibble-macos-arm64 extra="" ;;
	Darwin-x86_64) asset=nibble-macos-amd64 extra="" ;;
	*) asset="" extra=nibble.png ;;
	esac
	if [ "$os" != Linux ] && [ "$os" != Darwin ]; then
		echo "This script is for Linux and macOS. See the README for other systems." >&2
		return 1
	fi
	if [ "$os" = Darwin ] && [ -n "$autostart" ]; then
		echo "--autostart works on Linux only." >&2
		return 1
	fi

	if [ -f "$0" ]; then cd "$(dirname "$0")"; fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	if [ -z "${NIBBLE_BASE:-}" ] && command -v go >/dev/null && grep -qx 'module nibble' go.mod 2>/dev/null; then
		asset=nibble
		go build -o "$tmp/$asset" .
		cp packaging/nibble.png "$tmp/"
	else
		if [ -z "$asset" ]; then
			echo "No download for $(uname -m) yet. Build from source: see the README." >&2
			return 1
		fi
		base="${NIBBLE_BASE:-https://github.com/rex9840/nibble/releases/latest/download}"
		for f in "$asset" $extra SHA256SUMS; do
			curl -fsSL "$base/$f" -o "$tmp/$f"
		done
		sha="sha256sum"
		command -v sha256sum >/dev/null || sha="shasum -a 256"
		for f in "$asset" $extra; do
			(cd "$tmp" && grep " $f\$" SHA256SUMS | $sha -c - >/dev/null)
		done
	fi

	mkdir -p "$bin"
	install -m 755 "$tmp/$asset" "$bin/nibble"
	if [ "$os" = Darwin ]; then
		echo "Installed $bin/nibble. Start it with: $bin/nibble &"
		return
	fi
	mkdir -p "$(dirname "$entry")" "$(dirname "$icon")"
	install -m 644 "$tmp/nibble.png" "$icon"
	cat >"$entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Nibble
Comment=Pixel desktop pet with a focus timer
Exec="$bin/nibble"
Icon=$icon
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
