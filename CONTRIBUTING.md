# Contributing

Run `go test ./...` and `go vet ./...` before a pull request.

## Layout

| Path | What is in it |
|---|---|
| `pet/` | Life simulation, no graphics |
| `art/` | Built-in sprites, drawn in code |
| `main.go`, `ui.go` | Window, input, menus |
| `focus.go`, `fetch.go`, `skin.go` | Timer, ball game, custom creatures |

## Rules for features

From [FINDINGS.md](FINDINGS.md):

1. Nothing moves or makes a sound during focus.
2. No guilt: no pleading, streaks or penalties for leaving.
3. Nothing leaves the user's computer.
4. Claim only what has evidence.

## Art

Only add art you drew or may share. New creatures need no code; see the README.
