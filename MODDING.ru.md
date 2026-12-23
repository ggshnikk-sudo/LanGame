# Руководство по модам LanGame (Lua)

Этот документ описывает, как писать игровые моды для LanGame.

[English version](MODDING.md)

## Общая схема

- Моды — это Lua-файлы в папке `mods/`.
- Каждый файл загружается при запуске программы.
- Каждый файл должен вернуть одну таблицу с описанием игры.
- Логика мода выполняется на хосте. Клиенты только отправляют ходы и отображают состояние.
- Моды используют те же лобби, экран правил и TCP-транспорт, что и встроенные игры.
- При подключении хост отправляет клиенту список игр (включая названия и правила). Подключившийся клиент может открыть экран «Правила» и прочитать правила мода даже без локального `.lua`-файла.

## Расположение файла

Положите файл в:

```text
mods/my_game.lua
```

Имя файла не обязано совпадать с id игры, но лучше использовать понятное имя.

## Таблица игры

Файл мода должен вернуть таблицу со следующими полями:

| Поле | Тип | Обязательно | Описание |
|---|---|---:|---|
| `id` | string | да | Уникальный id игры. Используйте стабильный id, например `my_game_mod`. |
| `name_en` | string | нет | Название игры на английском. |
| `name_ru` | string | нет | Название игры на русском. |
| `min_players` | number | да | Минимальное число игроков. |
| `max_players` | number | да | Максимальное число игроков. |
| `rules_en` | string | нет | Правила на английском. |
| `rules_ru` | string | нет | Правила на русском. |
| `new_match` | function | да | Создаёт новый матч. |

### Фоллбек локали

Если одна локаль не заполнена, LanGame использует другую.

- Если `name_ru` пустой, берётся `name_en`.
- Если `name_en` пустой, берётся `name_ru`.
- То же самое работает для `rules_en` и `rules_ru`.

## `new_match(players, names)`

`new_match` вызывается хостом при старте игры.

Аргументы:

- `players`: массив id игроков (строки), в порядке ходов.
- `names`: таблица соответствия id игрока и отображаемого имени.

Возвращаемые значения:

- успех: `match_table, nil`
- ошибка: `nil, "текст ошибки"`

Пример:

```lua
function game.new_match(players, names)
  local m = {}
  -- инициализация состояния
  return m, nil
end
```

## Объект матча

Таблица, которую возвращает `new_match`, должна реализовать эти методы.

### `m:active_player()`

Возвращает id игрока, который должен ходить сейчас, или `""`, если активного игрока нет.

### `m:is_over()`

Возвращает `true`, если матч завершён, иначе `false`.

### `m:handle_move(player_id, move)`

Вызывается, когда игрок отправляет ход.

Аргументы:

- `player_id`: id игрока, отправившего ход.
- `move`: строка, которую ввёл/отправил клиент.

Возвращаемое значение:

- `nil` (или отсутствие значения) означает, что ход принят.
- строка означает, что ход отклонён; эта строка трактуется как ошибка.

Хост проверяет ходы через эту функцию. Не полагайтесь на проверку на клиенте.

### `m:view(player_id, lang)`

Возвращает состояние, которое нужно показать конкретному игроку.

Аргументы:

- `player_id`: игрок, для которого строится вид.
- `lang`: `"en"` или `"ru"`.

Нужно вернуть таблицу с полями:

| Поле | Тип | Описание |
|---|---|---|
| `board` | массив строк | Основное поле/состояние игры (строки для вывода). |
| `status_line` | string | Основная строка статуса (ход, победитель, подсказка). |
| `prompt` | string | Подсказка по вводу. |
| `your_turn` | boolean | Может ли этот игрок действовать сейчас. |
| `game_over` | boolean | Завершён ли матч. |
| `winner` | string | id победителя или пустая строка. |
| `log` | массив строк | Последние действия/события. |
| `active_id` | string | id активного игрока или пустая строка. |

## Реалтайм-игры (`tick`)

Для пошаговых игр достаточно `handle_move` и `view`.

Для игр с таймером, кд или гонкой добавьте необязательный метод:

```lua
function m:tick(now_ms)
  -- now_ms: время хоста в миллисекундах
  -- вернуть true, если видимое состояние изменилось
  return false
end
```

Примечания:

- Хост вызывает `tick` примерно 4 раза в секунду.
- Возвращайте `true` только когда клиентам нужно разослать обновлённое состояние.
- Держите `tick` быстрым: он выполняется в игровом цикле хоста.
- Реалтайм-моды используют тот же TCP-канал и то же лобби.

## Формат хода

Ход — это обычная строка. Формат определяет ваш мод.

Примеры:

- `5`
- `e2 e4`
- `2 3`
- `easy`
- `F 1 1`

Проверяйте формат в `handle_move` и возвращайте понятную строку ошибки при неверном вводе.

## Полный пример

Рабочий пример для двух игроков: [`mods/reach15.lua`](mods/reach15.lua).

Минимальный пример:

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

## Ограничения и песочница

- Моды выполняются на машине хоста. В LanGame есть минимальная Lua-песочница: загружаются только безопасные библиотеки (`base`, `table`, `string`, `math`, `coroutine`).
- Опасные API недоступны: `os`, `io`, `debug`, `package`/`require`, `dofile`, `loadfile`, `load`.
- Вызовы мода выполняются с таймаутом (2 секунды), чтобы бесконечный цикл не зависал хост. Если мод превысил лимит или упал с ошибкой, вызов завершается ошибкой, а хост продолжает работать.
- Моды загружаются при старте. После изменения мода перезапустите LanGame.
- API намеренно небольшой: метаданные игры, создание матча, обработка хода, отрисовка состояния, необязательный tick.
- Сетевой транспорт и проверка потока ходов контролируются LanGame; мод задаёт правила и состояние игры.

## Язык мода (`game.lang`, `m:set_lang(lang)`)

Перед вызовом `new_match` поле `game.lang` устанавливается в локаль хоста (`"en"` или `"ru"`).
Матч также может реализовать необязательный метод `m:set_lang(lang)`: хост вызывает его при
смене общего языка (например, если к игре подключился игрок с русской локалью).
Используйте его, чтобы переключать словари и локализованный контент:

```lua
function m:set_lang(lang)
  self.lang = lang
  if not self.over then pick_word(lang) end
end
```

В `m:view(player_id, lang)` всегда передаётся язык конкретного зрителя.
