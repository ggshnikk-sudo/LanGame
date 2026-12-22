# LanGame modding (Lua)

LanGame loads mods from the `mods/` directory. Each `.lua` file must return a game table.

## Minimal contract

```lua
local game = {
  id = "my_game_mod",
  name_en = "My Game",
  name_ru = "Моя игра",
  min_players = 2,
  max_players = 2,
  rules_en = "Rules in English.",
  rules_ru = "Правила на русском."
}

function game.new_match(players, names)
  local m = { players = players, names = names, turn = 1, done = false, winner = "" }

  function m:active_player()
    if self.done then return "" end
    return self.players[self.turn]
  end

  function m:is_over()
    return self.done
  end

  function m:handle_move(player_id, move)
    if self:is_over() then return "game is over" end
    if player_id ~= self:active_player() then return "not your turn" end
    -- validate and apply move
    return nil -- nil means ok; return error string for invalid move
  end

  function m:view(player_id, lang)
    return {
      board = {"..."},
      status_line = "...",
      prompt = "...",
      your_turn = (player_id == self:active_player()),
      game_over = self:is_over(),
      winner = self.winner,
      log = {},
      active_id = self:active_player()
    }
  end

  return m, nil
end

return game
```

## Real-time and socket games

Turn-based mods use `handle_move` and `view`. For real-time games (cooldowns, timers, races), add an optional `tick` function:

```lua
function m:tick(now_ms)
  -- called by the host about 4 times per second
  -- return true when the view changed and clients should be updated
  return true
end
```

The host runs all mod logic over the same TCP connection and validates every move. Socket games share the lobby and rules UI with built-in games.

## Notes

- `handle_move` returns `nil` on success, or an error string.
- `view` returns the state rendered for a specific player.
- The host runs the game logic, so mods are trusted code.
- See `mods/reach15.lua` for a working example.
