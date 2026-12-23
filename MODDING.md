# LanGame modding guide (Lua)

This document describes how to write game mods for LanGame.

[Русская версия](MODDING.ru.md)

## Overview

- Mods are Lua files in the `mods/` directory.
- Each file is loaded at program startup.
- Each file must return one table that describes a game.
- The host runs mod logic. Clients only send moves and render state.
- Mods use the same lobby, rules screen, and TCP transport as built-in games.
- When a client connects, the host sends the game list (including names and rules). Connected clients can open the Rules screen and read mod rules without having the `.lua` file locally.

## File location

Place a file in:

```text
mods/my_game.lua
```

The file name does not have to match the game id, but using a clear name is recommended.

## Game table

A mod file must return a table with these fields:

| Field | Type | Required | Description |
|---|---|---:|---|
| `id` | string | yes | Unique game id. Use a stable id, for example `my_game_mod`. |
| `name_en` | string | no | English game name. |
| `name_ru` | string | no | Russian game name. |
| `min_players` | number | yes | Minimum players. |
| `max_players` | number | yes | Maximum players. |
| `rules_en` | string | no | Rules text in English. |
| `rules_ru` | string | no | Rules text in Russian. |
| `new_match` | function | yes | Creates a new match instance. |

### Locale fallback

If one locale is missing, LanGame uses the other one.

- If `name_ru` is empty, the game uses `name_en`.
- If `name_en` is empty, the game uses `name_ru`.
- The same fallback applies to `rules_en` and `rules_ru`.

## `new_match(players, names)`

`new_match` is called by the host when a game starts.

Arguments:

- `players`: array of player IDs (strings), in turn order.
- `names`: table mapping player ID to display name.

Return values:

- on success: `match_table, nil`
- on error: `nil, "error message"`

Example:

```lua
function game.new_match(players, names)
  local m = {}
  -- initialize state
  return m, nil
end
```

## Match object

The table returned by `new_match` must provide these methods.

### `m:active_player()`

Returns the player ID whose turn it is, or `""` when there is no active player.

### `m:is_over()`

Returns `true` when the match is finished, otherwise `false`.

### `m:handle_move(player_id, move)`

Called when a player sends a move.

Arguments:

- `player_id`: ID of the player who sent the move.
- `move`: string entered/sent by the client.

Return value:

- `nil` (or no value) means the move was accepted.
- a string means the move was rejected; the string is treated as an error.

The host validates moves by calling this function. Do not trust client-side checks.

### `m:view(player_id, lang)`

Returns the state that should be shown to a specific player.

Arguments:

- `player_id`: the player receiving this view.
- `lang`: `"en"` or `"ru"`.

Return a table with these fields:

| Field | Type | Description |
|---|---|---|
| `board` | array of strings | Lines shown as the main board/state area. |
| `status_line` | string | Main status line (turn, winner, instructions). |
| `prompt` | string | Input hint for the player. |
| `your_turn` | boolean | Whether this player can act now. |
| `game_over` | boolean | Whether the match is finished. |
| `winner` | string | Winner player ID, or empty string. |
| `log` | array of strings | Recent actions/events. |
| `active_id` | string | Current active player ID, or empty string. |

## Language (`game.lang`, `m:set_lang(lang)`)

Before `new_match` runs, `game.lang` is set to the host's locale (`"en"` or `"ru"`).
A match table can also provide an optional `m:set_lang(lang)` method; the host calls it
whenever the shared locale changes (for example, when a Russian-locale player joins).
Use it to switch word banks or localized content:

```lua
function m:set_lang(lang)
  self.lang = lang
  if not self.over then pick_word(lang) end
end
```

`m:view(player_id, lang)` always receives the viewing player's locale.

## Real-time games (`tick`)

Turn-based games only need `handle_move` and `view`.

For real-time games (timers, cooldowns, races), add an optional method:

```lua
function m:tick(now_ms)
  -- now_ms: host time in milliseconds
  -- return true if the visible state changed
  return false
end
```

Notes:

- The host calls `tick` about 4 times per second.
- Return `true` only when clients should receive an updated view.
- Keep `tick` fast. It runs on the host game loop.
- Real-time mods still use the same TCP connection and lobby.

## Move format

Moves are plain strings. Your mod defines the format.

Examples:

- `5`
- `e2 e4`
- `2 3`
- `easy`
- `F 1 1`

Validate the format in `handle_move` and return a clear error string for invalid input.

## Full example

See [`mods/reach15.lua`](mods/reach15.lua) for a working two-player mod.

Minimal example:

```lua
local game = {
  id = "coin_mod",
  name_en = "Coin Flip",
  name_ru = "Монетка",
  min_players = 2,
  max_players = 2,
  rules_en = "Two players pick heads or tails. First move wins this demo.",
  rules_ru = "Два игрока выбирают heads или tails. Первый ход выигрывает в этом примере."
}

function game.new_match(players, names)
  local m = {
    players = players,
    names = names,
    winner = "",
    done = false,
    last = ""
  }

  function m:active_player()
    if self.done then return "" end
    return self.players[1]
  end

  function m:is_over()
    return self.done
  end

  function m:handle_move(player_id, move)
    if self.done then return "game is over" end
    if player_id ~= self.players[1] then return "not your turn" end
    if move ~= "heads" and move ~= "tails" then
      return "type heads or tails"
    end
    self.last = (self.names[player_id] or player_id) .. ": " .. move
    self.winner = player_id
    self.done = true
    return nil
  end

  function m:view(player_id, lang)
    local prompt = "heads / tails"
    local status = "Waiting for first move"
    if lang == "ru" then
      status = "Ожидание первого хода"
    end
    if self.done then
      status = "Winner: " .. (self.names[self.winner] or self.winner)
      if lang == "ru" then
        status = "Победитель: " .. (self.names[self.winner] or self.winner)
      end
    end
    return {
      board = { "Demo mod" },
      status_line = status,
      prompt = prompt,
      your_turn = (player_id == self:active_player()),
      game_over = self.done,
      winner = self.winner,
      log = { self.last },
      active_id = self:active_player()
    }
  end

  return m, nil
end

return game
```

## Limitations and sandbox

- Mods run on the host machine. LanGame uses a minimal Lua sandbox: only safe libraries are loaded (`base`, `table`, `string`, `math`, `coroutine`).
- Dangerous APIs are not available: `os`, `io`, `debug`, `package`/`require`, `dofile`, `loadfile`, `load`.
- Mod calls run with a timeout (2 seconds) to prevent infinite loops from freezing the host. If a mod times out or errors, that call fails; the host keeps running.
- Mods are loaded at startup. Restart LanGame after changing a mod.
- The API is intentionally small: game metadata, match creation, move handling, view rendering, optional tick.
- Network transport and validation flow are controlled by LanGame; mods define game rules and state.
