# Nibble

<img src="packaging/nibble.png" width="128" alt="Nibble, an egg hatchling in its shell">

A pixel desktop pet that lives a whole life and reminds you to take breaks.
Written in Go with [Ebitengine](https://ebitengine.org).

<img src="packaging/demo.gif" width="512" alt="Nibble at different ages: blowing bubbles, holding a balloon, listening to music, bathing, pouting, under a rainbow, knitting, and watching a UFO">

## Install

**Linux** (x86-64, Ubuntu 22.04 or newer and similar):

```sh
curl -fsSL https://raw.githubusercontent.com/rex9840/nibble/main/install.sh | sh
```

**Windows** (PowerShell):

```powershell
irm https://raw.githubusercontent.com/rex9840/nibble/main/install.ps1 | iex
```

**New to the terminal?**
1. Open it: on Windows press Start, type `PowerShell`, press Enter. On Linux press `Ctrl`+`Alt`+`T`. On a Mac open **Terminal**.
2. Copy the line above, paste it (`Ctrl`+`Shift`+`V` on Linux, right-click in PowerShell) and press Enter.
3. **Right-click the egg** (or press and hold it) to see the menu.

Then start **Nibble** from your app menu or Start menu. No administrator rights needed.
Both scripts download the [latest release](https://github.com/rex9840/nibble/releases/latest) and check it against its `SHA256SUMS`.
To update, right-click Nibble → **options** → **update**, then quit and reopen it. Running the install line again also works.

| | Linux | Windows |
|---|---|---|
| Start at login | end the line with `sh -s -- --autostart` | first run `$env:NIBBLE_AUTOSTART=1` |
| Uninstall | end the line with `sh -s -- --uninstall` | first run `$env:NIBBLE_UNINSTALL=1` |
| Your pet's save | `~/.config/nibble/save.json` | `%AppData%\nibble\save.json` |

Uninstalling keeps the save. Nibble goes online only when you choose **update**, to download from GitHub.
The Windows program is not signed, so Windows may warn you if you download it by hand.

**macOS** (Apple silicon or Intel): use the Linux line above in Terminal, then run `~/.local/bin/nibble &`.
The macOS build is unsigned, and nobody has run it yet.

Tested on Pop!_OS GNOME with X11. On Windows and macOS, nobody has played it yet. Wayland is untested.

## Build from source

Needs Go 1.25+. On Debian, Ubuntu or Pop!_OS:

```sh
sudo apt install gcc libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
git clone https://github.com/rex9840/nibble && cd nibble
go run .        # try it
./install.sh    # or install this copy
```

## Use

| Do | What happens |
|---|---|
| Right-click, or press and hold the pet | Menu; **Esc** or **back** goes back, and the wheel scrolls the diary |
| Click the pet | Pat |
| Drag the pet | Pick it up; let go and it falls |
| Special day | Click the three things around the pet to celebrate; it stays open until the next one |
| **collection** | Stickers for surprises seen and special days played |
| **magic** off | No random surprises (under **options**) |
| Leave it for 2 minutes | It plays by itself, in ways that suit its age |
| **calendar** | Its own month: one of your hours is one of its days, with special days to celebrate |
| **focus** | It sits still and silent while you work, and its needs pause |
| Break | It chimes, gets a treat and strolls; afterwards it asks for nothing for 5 minutes |
| **5 more min** | 5 more quiet minutes, no penalty |
| **fetch** | Click along the bottom of the screen to throw a ball; hold longer to throw hard and it comes round the other side; three catches end it |
| **hide & seek** | It runs off, hides under a bush somewhere on your screen and calls; click it three times to win. Right-click stops. It starts only when you choose it or accept a `play?` |
| **follow** | It trots after your pointer and stays beside it. Click it to stop, or it gives up after a minute |
| Captions | Put the mouse on it to see what it is doing, such as `knitting` |
| Needs | Hungry or bored, it shows it where it sits, with a face and a small silent bubble. It does not follow you around |
| Bored | Left alone for 10 minutes, or unhappy, it walks a few steps along the floor towards your pointer and asks `play?` without a sound. Click it or the bubble for hide and seek. At most once in 20 minutes; ignored twice, it rests an hour. Never during focus or the quiet after a break, or with **moods** or **magic** off |
| Focus sessions | 1 earns a bow, 5 a cap, 15 a crown |
| **options** | sound, moods, can die, pet, hat, magic, big (larger window and text), rename (type up to 10 characters, Enter), update |
| **moods** off | It never looks sad or sick and never asks for anything |
| **can die yes** | On by default: after a day with no care it is very ill, after two it dies. Only time with Nibble open counts, so a weekend with it closed or the computer asleep is safe. **can die no** turns this off |
| **pet off** | No pet, only a small timer. Click it to start or stop |

Flags: `-focus 25` and `-break 5` (minutes), `-fast` (a whole life in 10 minutes, separate save), `-skin folder`,
`-clickthrough` (clicks pass through, focus and breaks repeat on their own; stop it with `pkill nibble`, or Task Manager on Windows).

A pet lives about 7 real days: egg, baby, child, teen, adult, elder.

![Egg, baby, child, teen, three differently raised adults, and an elder](packaging/stages.png)

What you do day to day slowly shapes its courage, mood, patience and trust; the diary notes a clear change, such as "Getting braver." Time you spend away or focusing never counts against you. Nibble counts you as away when it is closed, or when the pointer has not moved for 10 minutes, and a finished focus session counts as care.

A clear trait also changes what it does. A bold pet walks further to ask `play?` and a shy one stays put. A restless one asks sooner and a patient one later. A calm one takes more pats before it pouts and a fussy one fewer. A trusting one bursts into hearts more often, and a wary one flinches at the first pat.

Every hatchling has two little horns. A grown pet's body shows who it became: the colour is its strongest trait and the pattern its next one. Courage is honey yellow with a diamond, calm is teal with a crescent, patience is sage with three dots, trust is lavender with a heart. The colour starts to show in the teen.

## Make your own creature

A folder with two files; no code. Try `go run . -skin skins/example`.

- `sheet.png`: one row of square frames (8 to 128 px, up to 64 frames).
- `skin.json`: the frame `size` and `animations`. `idle` is required.

Animation names: `idle`, `walk`, `eat`, `play`, `happy`, `sad`, `sick`, `sleep`, `dead`.
Prefix a life stage for a different look, such as `egg.idle` or `baby.walk`.
Without `egg.idle`, the egg uses `idle`. Only share art you have the right to share.

## Why it behaves this way

[FINDINGS.md](docs/FINDINGS.md) has our conclusions, [RESEARCH.md](docs/RESEARCH.md) the papers behind them.

## Licence

The code is MIT ([LICENSE](LICENSE)). The name, art, animations and tunes are
not: all rights reserved ([ASSETS-LICENSE.md](ASSETS-LICENSE.md)).
