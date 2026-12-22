package game

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Minesweeper struct{}

const minesweeperRulesEN = "Players: 2-6. This is a real-time race over the same TCP connection.\n\n" +
	"On the first move choose difficulty: easy, medium, or hard. The host builds one shared field.\n" +
	"Reveal a cell with: ROW COL (1-based). Flag a cell with: F ROW COL.\n" +
	"The first player to reveal all safe cells wins. Revealing a mine gives that player a cooldown of 2 * difficulty level seconds:\n" +
	"easy = 2s, medium = 4s, hard = 6s. During cooldown the player's moves are rejected.\n" +
	"Flags help the whole table and do not decide the winner."

const minesweeperRulesRU = "Игроков: 2-6. Это гонка в реальном времени поверх того же TCP-соединения.\n\n" +
	"Первым ходом выберите сложность: easy, medium или hard. Хост создаёт одно общее поле.\n" +
	"Открыть клетку: СТРОКА СТОЛБЕЦ (нумерация с 1). Поставить флаг: F СТРОКА СТОЛБЕЦ.\n" +
	"Первый, кто откроет все безопасные клетки, побеждает. Подрыв на мине даёт игроку кд 2 * уровень сложности секунд:\n" +
	"easy = 2с, medium = 4с, hard = 6с. Во время кд ходы игрока отклоняются.\n" +
	"Флаги помогают всему столу и не влияют на победу."

func (Minesweeper) Info() Info {
	return Info{
		ID:         "minesweeper",
		MinPlayers: 2,
		MaxPlayers: 6,
		NameEN:     "Minesweeper Race",
		NameRU:     "Сапёр-гонка",
		RulesEN:    minesweeperRulesEN,
		RulesRU:    minesweeperRulesRU,
	}
}

type msDifficulty struct {
	name   string
	rows   int
	cols   int
	mines  int
	level  int
}

var msDifficulties = map[string]msDifficulty{
	"easy":   {name: "easy", rows: 9, cols: 9, mines: 10, level: 1},
	"medium": {name: "medium", rows: 12, cols: 12, mines: 24, level: 2},
	"hard":   {name: "hard", rows: 16, cols: 16, mines: 40, level: 3},
}

func (Minesweeper) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) < 2 || len(playerIDs) > 6 {
		return nil, fmt.Errorf("minesweeper requires 2-6 players")
	}
	m := &msMatch{
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		scores:  map[string]int{},
		cooldown: map[string]time.Time{},
		log:     []string{},
		started: false,
	}
	for _, id := range playerIDs {
		m.scores[id] = 0
	}
	return m, nil
}

type msMatch struct {
	players  []string
	names    map[string]string
	scores   map[string]int
	cooldown map[string]time.Time
	diff     msDifficulty
	mines    map[[2]int]bool
	revealed map[[2]int]bool
	flagged  map[[2]int]bool
	log      []string
	started  bool
	winner   string
	now      time.Time
}

func (m *msMatch) ActivePlayer() string { return "" }
func (m *msMatch) IsOver() bool         { return m.winner != "" }

func (m *msMatch) cooldownLeft(playerID string, now time.Time) time.Duration {
	until, ok := m.cooldown[playerID]
	if !ok {
		return 0
	}
	if now.After(until) {
		return 0
	}
	return until.Sub(now)
}

func (m *msMatch) Tick(now time.Time) bool {
	m.now = now
	return m.started && !m.IsOver()
}

func (m *msMatch) HandleMove(playerID, move string) error {
	now := time.Now()
	m.now = now
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if left := m.cooldownLeft(playerID, now); left > 0 {
		return fmt.Errorf("cooldown: %d second(s)", int(left.Seconds())+1)
	}
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(move)))
	if len(parts) == 0 {
		return fmt.Errorf("enter difficulty, cell, or flag command")
	}
	if !m.started {
		d, ok := msDifficulties[parts[0]]
		if !ok {
			return fmt.Errorf("choose difficulty: easy, medium, or hard")
		}
		m.started = true
		m.diff = d
		m.mines = map[[2]int]bool{}
		m.revealed = map[[2]int]bool{}
		m.flagged = map[[2]int]bool{}
		m.randomizeMines(playerID)
		m.log = append(m.log, fmt.Sprintf("%s: %s %dx%d, mines %d", displayName(m.names, playerID), d.name, d.rows, d.cols, d.mines))
		return nil
	}
	if len(parts) == 3 && parts[0] == "f" {
		return m.flag(playerID, parts[1], parts[2])
	}
	if len(parts) == 2 {
		return m.reveal(playerID, parts[0], parts[1])
	}
	return fmt.Errorf("use: ROW COL or F ROW COL")
}

func (m *msMatch) randomizeMines(firstPlayer string) {
	total := m.diff.rows * m.diff.cols
	idx := rand.Perm(total)[:m.diff.mines]
	first := [2]int{m.diff.rows / 2, m.diff.cols / 2}
	for _, i := range idx {
		cell := [2]int{i / m.diff.cols, i % m.diff.cols}
		if cell == first {
			cell = [2]int{0, 0}
		}
		m.mines[cell] = true
	}
}

func (m *msMatch) parseCell(a, b string) ([2]int, error) {
	r, err1 := strconv.Atoi(a)
	c, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil {
		return [2]int{}, fmt.Errorf("row and column must be numbers")
	}
	r--
	c--
	if r < 0 || r >= m.diff.rows || c < 0 || c >= m.diff.cols {
		return [2]int{}, fmt.Errorf("cell out of range")
	}
	return [2]int{r, c}, nil
}

func (m *msMatch) flag(playerID, a, b string) error {
	cell, err := m.parseCell(a, b)
	if err != nil {
		return err
	}
	if m.revealed[cell] {
		return fmt.Errorf("cell is already revealed")
	}
	if m.flagged[cell] {
		delete(m.flagged, cell)
		m.log = append(m.log, fmt.Sprintf("%s: removed flag at %d,%d", displayName(m.names, playerID), cell[0]+1, cell[1]+1))
	} else {
		m.flagged[cell] = true
		m.log = append(m.log, fmt.Sprintf("%s: flag at %d,%d", displayName(m.names, playerID), cell[0]+1, cell[1]+1))
	}
	return nil
}

func (m *msMatch) reveal(playerID, a, b string) error {
	cell, err := m.parseCell(a, b)
	if err != nil {
		return err
	}
	if m.revealed[cell] {
		return fmt.Errorf("cell is already revealed")
	}
	if m.flagged[cell] {
		return fmt.Errorf("cell is flagged")
	}
	if m.mines[cell] {
		m.cooldown[playerID] = time.Now().Add(time.Duration(2*m.diff.level) * time.Second)
		m.log = append(m.log, fmt.Sprintf("%s: mine! cooldown %ds", displayName(m.names, playerID), 2*m.diff.level))
		m.trimLog()
		return nil
	}
	m.revealed[cell] = true
	delete(m.flagged, cell)
	m.scores[playerID]++
	m.log = append(m.log, fmt.Sprintf("%s: revealed %d,%d", displayName(m.names, playerID), cell[0]+1, cell[1]+1))
	m.trimLog()
	safeTotal := m.diff.rows*m.diff.cols - m.diff.mines
	if m.scores[playerID] >= safeTotal {
		m.winner = playerID
	}
	return nil
}

func (m *msMatch) trimLog() {
	if len(m.log) > 8 {
		m.log = m.log[len(m.log)-8:]
	}
}

func (m *msMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	view := protocol.GameState{
		GameID:   "minesweeper",
		GameName: Minesweeper{}.Info().Name(lang),
		Log:      append([]string{}, m.log...),
	}
	if !m.started {
		view.StatusLine = i18n.T(lang, i18n.ChooseDifficulty)
		view.Prompt = "easy | medium | hard"
		view.Log = append(view.Log, i18n.T(lang, i18n.Actors)+": "+strings.Join(m.playerNames(), ", "))
		return view
	}
	minesLabel := "mines"
	if lang == i18n.RU {
		minesLabel = "мины"
	}
	board := []string{fmt.Sprintf("%s %dx%d, %s: %d", m.diff.name, m.diff.rows, m.diff.cols, minesLabel, m.diff.mines)}
	header := "    "
	for c := 1; c <= m.diff.cols; c++ {
		header += fmt.Sprintf("%2d", c)
	}
	board = append(board, header)
	for r := 0; r < m.diff.rows; r++ {
		line := fmt.Sprintf("%2d  ", r+1)
		for c := 0; c < m.diff.cols; c++ {
			cell := [2]int{r, c}
			switch {
			case m.revealed[cell]:
				n := m.adjacentMines(cell)
				if n == 0 {
					line += " ."
				} else {
					line += fmt.Sprintf("%2d", n)
				}
			case m.flagged[cell]:
				line += " F"
			default:
				line += " #"
			}
		}
		board = append(board, line)
	}
	safeTotal := m.diff.rows*m.diff.cols - m.diff.mines
	scoreLines := []string{}
	for _, id := range m.players {
		left := m.cooldownLeft(id, m.now)
		cd := ""
		if left > 0 {
			cd = fmt.Sprintf(" [CD %ds]", int(left.Seconds())+1)
		}
		scoreLines = append(scoreLines, fmt.Sprintf("%s: %d/%d%s", displayName(m.names, id), m.scores[id], safeTotal, cd))
	}
	board = append(board, "", strings.Join(scoreLines, "  "))
	view.Board = board
	if m.winner != "" {
		view.StatusLine = i18n.T(lang, i18n.Winner) + ": " + displayName(m.names, m.winner)
		view.GameOver = true
		view.Winner = m.winner
	} else {
		if lang == i18n.RU {
			view.StatusLine = "Стрелки: курсор  Enter: открыть  F: флаг  (или ввод: строка столбец / F строка столбец)"
		} else {
			view.StatusLine = "Arrows: cursor  Enter: reveal  F: flag  (or type: row col / F row col)"
		}
		if left := m.cooldownLeft(playerID, m.now); left > 0 {
			view.Prompt = fmt.Sprintf(i18n.T(lang, i18n.CooldownLeft), int(left.Seconds())+1)
		} else {
			view.Prompt = ">"
		}
	}
	return view
}

func (m *msMatch) adjacentMines(cell [2]int) int {
	n := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			c := [2]int{cell[0] + dr, cell[1] + dc}
			if m.mines[c] {
				n++
			}
		}
	}
	return n
}

func (m *msMatch) playerNames() []string {
	out := []string{}
	for _, id := range m.players {
		out = append(out, displayName(m.names, id))
	}
	return out
}
