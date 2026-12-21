package game

import (
	"fmt"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Connect4 struct{}

func (Connect4) Info() Info {
	return Info{
		ID:         "connect4",
		MinPlayers: 2,
		MaxPlayers: 2,
		NameEN:     "Connect Four",
		NameRU:     "Четыре в ряд",
		RulesEN: "Two players drop discs into a 7-column, 6-row board.\n" +
			"On your turn choose a column number (1-7). The disc falls to the lowest free cell.\n" +
			"The first player to connect four discs in a row (horizontal, vertical, or diagonal) wins.\n" +
			"If the board is full with no winner, the game is a draw.",
		RulesRU: "Два игрока по очереди бросают фишки в поле 7 столбцов на 6 рядов.\n" +
			"В свой ход выберите номер столбца (1-7). Фишка падает в самую нижнюю свободную клетку.\n" +
			"Первый, кто соберёт четыре фишки в ряд (по горизонтали, вертикали или диагонали), побеждает.\n" +
			"Если поле заполнено и победителя нет, получается ничья.",
	}
}

func (Connect4) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) != 2 {
		return nil, fmt.Errorf("connect4 requires 2 players")
	}
	m := &c4Match{
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		marks:   map[string]string{playerIDs[0]: "X", playerIDs[1]: "O"},
	}
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			m.board[r][c] = "."
		}
	}
	return m, nil
}

type c4Match struct {
	board   [6][7]string
	players []string
	names   map[string]string
	marks   map[string]string
	turn    int
	winner  string
	draw    bool
}

func (m *c4Match) ActivePlayer() string {
	if m.IsOver() {
		return ""
	}
	return m.players[m.turn%2]
}

func (m *c4Match) IsOver() bool { return m.winner != "" || m.draw }

func (m *c4Match) HandleMove(playerID, move string) error {
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}
	move = strings.TrimSpace(move)
	if len(move) != 1 || move[0] < '1' || move[0] > '7' {
		return fmt.Errorf("enter a column number from 1 to 7")
	}
	col := int(move[0] - '1')
	row := -1
	for r := 5; r >= 0; r-- {
		if m.board[r][col] == "." {
			row = r
			break
		}
	}
	if row < 0 {
		return fmt.Errorf("column is full")
	}
	mark := m.marks[playerID]
	m.board[row][col] = mark
	if m.hasFour(row, col, mark) {
		m.winner = playerID
		return nil
	}
	full := true
	for c := 0; c < 7; c++ {
		if m.board[0][c] == "." {
			full = false
			break
		}
	}
	if full {
		m.draw = true
		return nil
	}
	m.turn++
	return nil
}

func (m *c4Match) hasFour(row, col int, mark string) bool {
	dirs := [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		count := 1
		for s := 1; s < 4; s++ {
			r, c := row+d[0]*s, col+d[1]*s
			if r < 0 || r >= 6 || c < 0 || c >= 7 || m.board[r][c] != mark {
				break
			}
			count++
		}
		for s := 1; s < 4; s++ {
			r, c := row-d[0]*s, col-d[1]*s
			if r < 0 || r >= 6 || c < 0 || c >= 7 || m.board[r][c] != mark {
				break
			}
			count++
		}
		if count >= 4 {
			return true
		}
	}
	return false
}

func (m *c4Match) View(playerID string, lang i18n.Lang) protocol.GameState {
	name := func(id string) string { return displayName(m.names, id) }
	board := make([]string, 0, 8)
	board = append(board, " 1 2 3 4 5 6 7")
	for r := 0; r < 6; r++ {
		row := ""
		for c := 0; c < 7; c++ {
			row += " " + m.board[r][c]
		}
		board = append(board, row)
	}
	status := ""
	prompt := ""
	yourTurn := playerID == m.ActivePlayer()
	if m.winner != "" {
		status = fmt.Sprintf("%s: %s (%s)", i18n.T(lang, i18n.Winner), name(m.winner), m.marks[m.winner])
	} else if m.draw {
		status = i18n.T(lang, i18n.Draw)
	} else {
		status = fmt.Sprintf("%s: %s (%s)", i18n.T(lang, i18n.YourTurn), name(m.ActivePlayer()), m.marks[m.ActivePlayer()])
		if yourTurn {
			prompt = "1-7"
		} else {
			prompt = i18n.T(lang, i18n.WaitingTurn)
		}
	}
	return protocol.GameState{
		GameID:     "connect4",
		GameName:   Connect4{}.Info().Name(lang),
		Board:      board,
		StatusLine: status,
		Prompt:     prompt,
		YourTurn:   yourTurn,
		GameOver:   m.IsOver(),
		Winner:     m.winner,
		Log:        []string{fmt.Sprintf("X: %s", name(m.players[0])), fmt.Sprintf("O: %s", name(m.players[1]))},
		ActiveID:   m.ActivePlayer(),
	}
}
