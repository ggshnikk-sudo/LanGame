# LanGame

LanGame is a terminal (TUI) board game collection for local network play. It runs over TCP and uses a host-authoritative model: clients send moves, the host validates them and broadcasts the game state.

[Русская версия](README.ru.md)

## Features

- Terminal interface with menu, lobby, settings, and rules screen
- LAN play over TCP
- Host-authoritative move validation
- English and Russian interface
- Built-in games for different player counts
- Lua mods loaded from `mods/`

## Built-in games

| Game | Players | Type |
|---|---:|---|
| Tic-Tac-Toe | 2 | Fixed |
| Connect Four | 2 | Fixed |
| Nim | 2-4 | Range |
| Pig (dice) | 2-6 | Range |
| Chess (ASCII) | 2 | Fixed |
| Minesweeper Race | 2-6 | Real-time (TCP) |

## Requirements

- Go 1.22+ (the project currently uses the Go toolchain installed on the development machine)
- Windows, Linux, or macOS terminal

## Run

```powershell
go run ./cmd/langame
```

Build a binary:

```powershell
go build -o langame.exe ./cmd/langame
```

## Install

Build release binaries:

```powershell
./scripts/build-release.ps1
```

```sh
./scripts/build-release.sh
```

Install:

- Windows (per-user, Start Menu shortcut): `powershell -ExecutionPolicy Bypass -File .\scripts\install-windows.ps1`
- Linux (per-user, app launcher entry): `sh ./scripts/install-linux.sh`
- macOS (user Applications bundle): `sh ./scripts/install-macos.sh`

Windows installer packaging (Inno Setup): `packaging/windows/LanGame.iss`

## Play over LAN

1. One player opens **Host game**, sets a port (default `7777`), and starts the lobby.
2. Other players on the same network open **Join game** and enter the host address as `IP:PORT` (example: `192.168.1.10:7777`).
3. The host selects a game in the lobby.
4. The host starts the game when the player count matches the selected game.

The host checks every move. Invalid moves are rejected by the server.

## Controls

### Menu and settings

- Up/Down: navigate
- Enter: confirm
- Esc: back
- Left/Right or Enter on Language: switch English/Russian

### Lobby (host)

- Left/Right: change selected game
- Enter: start game
- Esc: leave lobby

### In game

- Text games: type a move and press Enter
- Chess: enter coordinates, for example `e2 e4`
- Minesweeper Race: arrows move cursor, Enter reveals, `F` places/removes flag
- Esc: host returns players to lobby; other players leave the match

## Minesweeper Race notes

- First move selects difficulty: `easy`, `medium`, or `hard`
- Open a cell: `row col` (or use cursor + Enter)
- Flag a cell: `F row col` (or use cursor + `F`)
- Hitting a mine gives a cooldown of `2 * difficulty level` seconds (easy 2s, medium 4s, hard 6s)

## Mods

LanGame loads Lua mods from `mods/`.

- Mod guide: [MODDING.md](MODDING.md)
- Russian mod guide: [MODDING.ru.md](MODDING.ru.md)
- Example mod: [`mods/reach15.lua`](mods/reach15.lua)

## Repository

This project uses [Volt](https://github.com/Volt-Dev-Org/Volt) for version control.
