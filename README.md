# LanGame

Small terminal board-game collection for LAN play over TCP.

## Features

- TUI lobby/menu in the terminal
- Host-authoritative gameplay (server validates moves)
- TCP networking for turn-based LAN play
- English and Russian UI
- Built-in games:
  - Tic-Tac-Toe (2 players)
  - Connect Four (2 players)
  - Nim (2-4 players)
  - Pig (2-6 players)
  - Chess (2 players, ASCII pieces)
  - Minesweeper Race (2-6 players, real-time cooldowns over TCP)
- Lua mod support (`mods/*.lua`), including `tick()` for real-time socket games

## Run

```powershell
go run ./cmd/langame
```

Build:

```powershell
go build -o langame.exe ./cmd/langame
```

## Play over LAN

1. One player chooses **Host game**, picks a port, and starts hosting.
2. Other players choose **Join game** and enter `IP:PORT` (for example `192.168.1.10:7777`).
3. The host selects a game in the lobby and starts it when enough players have joined.

All moves are validated by the host.

## Rules

Rules for each game are available in the in-game **Rules** menu.
