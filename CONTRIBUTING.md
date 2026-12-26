# Contributing

Run `go test ./...` and `go vet ./...` before a pull request.

## Layout

| Path | What is in it |
|---|---|
| `main.go` | Starts the app, nothing else |
| `internal/pet/` | Life simulation, no graphics |
| `internal/art/` | Built-in sprites, drawn in code |
| `internal/app/app.go`, `ui.go` | Window, input, menus |
| `internal/app/focus.go`, `fetch.go`, `skin.go`, `update.go` | Timer, ball game, custom creatures, updates |
| `docs/` | Research and findings |
| `packaging/`, `skins/` | Icons and pictures, example skin |

## Rules for features

From [FINDINGS.md](docs/FINDINGS.md):

1. Nothing moves or makes a sound during focus.
2. No guilt: no pleading, streaks or penalties for leaving.
3. Nothing leaves the user's computer.
4. Claim only what has evidence.

## Art

Only add art you drew or may share. By sending art or tunes you let rex9840 use
them under [ASSETS-LICENSE.md](ASSETS-LICENSE.md); code you send is MIT.
New creatures need no code; see the README.
