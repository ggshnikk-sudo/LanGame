local game = {
  id = "reach15_mod",
  name_en = "Reach 15 (Mod)",
  name_ru = "Доберись до 15 (мод)",
  min_players = 2,
  max_players = 2,
  rules_en = "Two players take turns adding 1, 2, or 3 to the shared total.\nThe player who makes the total reach exactly 15 wins.\nIf you go over 15, the move is not allowed.\nThis game is loaded from a Lua mod.",
  rules_ru = "Два игрока по очереди добавляют 1, 2 или 3 к общему счёту.\nИгрок, который доводит сумму ровно до 15, побеждает.\nПерейти за 15 нельзя.\nЭта игра загружается из Lua-мода."
}

local function name_of(names, id)
  local n = names[id]
  if n == nil or n == "" then
    return id
  end
  return n
end

function game.new_match(players, names)
  local m = {
    players = {players[1], players[2]},
    names = {[players[1]] = names[players[1]] or players[1], [players[2]] = names[players[2]] or players[2]},
    total = 0,
    turn = 1,
    winner = "",
    last = ""
  }

  function m:active_player()
    if self.winner ~= "" then
      return ""
    end
    return self.players[self.turn]
  end

  function m:is_over()
    return self.winner ~= ""
  end

  function m:handle_move(player_id, move)
    if self:is_over() then
      return "game is over"
    end
    if player_id ~= self:active_player() then
      return "not your turn"
    end
    local n = tonumber(move)
    if n == nil or (n ~= 1 and n ~= 2 and n ~= 3) then
      return "enter 1, 2, or 3"
    end
    if self.total + n > 15 then
      return "total cannot go over 15"
    end
    self.total = self.total + n
    self.last = name_of(self.names, player_id) .. " +" .. tostring(n) .. " = " .. tostring(self.total)
    if self.total == 15 then
      self.winner = player_id
      return nil
    end
    if self.turn == 1 then self.turn = 2 else self.turn = 1 end
    return nil
  end

  function m:view(player_id, lang)
    local status = ""
    local prompt = ""
    local your_turn = (player_id == self:active_player())
    if self.winner ~= "" then
      if lang == "ru" then
        status = "Победитель: " .. name_of(self.names, self.winner)
      else
        status = "Winner: " .. name_of(self.names, self.winner)
      end
    else
      local who = name_of(self.names, self:active_player())
      if lang == "ru" then
        status = "Ход: " .. who
        if your_turn then prompt = "введите 1, 2 или 3" else prompt = "ожидание хода..." end
      else
        status = "Turn: " .. who
        if your_turn then prompt = "enter 1, 2, or 3" else prompt = "waiting for turn..." end
      end
    end
    return {
      board = {
        "Total: " .. tostring(self.total) .. " / 15",
        "",
        "P1: " .. name_of(self.names, self.players[1]),
        "P2: " .. name_of(self.names, self.players[2])
      },
      status_line = status,
      prompt = prompt,
      your_turn = your_turn,
      game_over = self:is_over(),
      winner = self.winner,
      log = { self.last },
      active_id = self:active_player()
    }
  end

  return m, nil
end

return game
