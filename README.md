# Nibble

A pixel desktop pet that lives a whole life and reminds you to take breaks.
Written in Go with [Ebitengine](https://ebitengine.org).

## Run

Needs Go 1.25+. On Debian, Ubuntu or Pop!_OS:

```sh
sudo apt install gcc libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
go run .
```

Tested on Pop!_OS GNOME with X11 only. Wayland, macOS and Windows are untested.

## Use

| Do | What happens |
|---|---|
| Right-click | Menu |
| Click the pet | Pat |
| Drag the pet | Pick it up; let go and it falls |
| **focus** | It sits still and silent while you work, and its needs pause |
| Break | It chimes, gets a treat and strolls |
| **snooze** | 5 more quiet minutes, no penalty |
| **harsh** | Lets neglect end its life. Off by default |

Flags: `-focus 25` and `-break 5` (minutes), `-fast` (a whole life in 10 minutes, separate save), `-skin folder`.

A pet lives about 7 real days: egg, baby, child, teen, adult, elder.
The save file is `~/.config/nibble/save.json`. Nothing is sent anywhere.

## Make your own creature

A folder with two files; no code. Try `go run . -skin skins/example`.

- `sheet.png`: one row of square frames (8 to 128 px, up to 64 frames).
- `skin.json`: the frame `size` and `animations`. `idle` is required.

Animation names: `idle`, `walk`, `eat`, `play`, `happy`, `sad`, `sick`, `sleep`, `dead`.
Prefix a life stage for a different look, such as `egg.idle` or `baby.walk`.
Without `egg.idle`, the egg uses `idle`. Only share art you have the right to share.

## Why it behaves this way

[FINDINGS.md](FINDINGS.md) has our conclusions, [RESEARCH.md](RESEARCH.md) the papers behind them.

## Licence

MIT
