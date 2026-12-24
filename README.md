# Nibble

<img src="packaging/nibble.png" width="128" alt="Nibble, an egg hatchling in its shell">

A pixel desktop pet that lives a whole life and reminds you to take breaks.
Written in Go with [Ebitengine](https://ebitengine.org).

## Run

Needs Go 1.25+. On Debian, Ubuntu or Pop!_OS:

```sh
sudo apt install gcc libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
go run .
```

On Linux, `./install.sh` adds Nibble to your app menu; `./install.sh --autostart` also starts it at login.

Tested on Pop!_OS GNOME with X11. CI is set up to build for Windows and macOS, but nobody has run it there yet. Wayland is untested.

## Use

| Do | What happens |
|---|---|
| Right-click | Menu |
| Click the pet | Pat |
| Drag the pet | Pick it up; let go and it falls |
| **focus** | It sits still and silent while you work, and its needs pause |
| Break | It chimes, gets a treat and strolls |
| **snooze** | 5 more quiet minutes, no penalty |
| **fetch** | Click along the bottom of the screen to throw a ball; hold longer to throw hard and it comes round the other side; three catches end it |
| Focus sessions | 1 earns a bow, 5 a cap, 15 a crown |
| **options** | sound, moods, harsh, plain, hat, rename (type up to 10 characters, Enter) |
| **moods** off | It never looks sad or sick and never asks for anything |
| **harsh** on | Lets neglect end its life. Off by default |
| **plain** on | No pet, only a small timer. Click it to start or stop |

Flags: `-focus 25` and `-break 5` (minutes), `-fast` (a whole life in 10 minutes, separate save), `-skin folder`,
`-clickthrough` (clicks pass through, focus and breaks repeat on their own; stop it with `pkill nibble`).

A pet lives about 7 real days: egg, baby, child, teen, adult, elder.

![Egg, baby, child, teen, the adult forms lumen, moss and grump, and an elder](packaging/stages.png)

The adult form depends on average food, joy and tidiness until then: 70 or more gives lumen, 40 to 69 moss, less gives grump.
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
