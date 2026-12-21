package game

import (
	"fmt"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type TicTacToe struct{}

func (TicTacToe) Info() Info {
	return Info{
		ID:         "tictactoe",
		MinPlayers: 2,
		MaxPlayers: 2,
		NameEN:     "Tic-Tac-Toe",
		NameRU:     "Крестики-нолики",
		RulesEN: "Players take turns placing their mark (X or O) on a 3x3 grid.\n" +
			"Choose a cell number from 1 to 9.\n" +
			"The first player to get three marks in a row (horizontal, vertical, or diagonal) wins.\n" +
			"If all cells are filled and no one has three in a row, the game is a draw.",
		RulesRU: "Игроки по очереди ставят свой знак (X или O) на поле 3x3.\n" +
			"Выберите номер клетки от 1 до 9.\n" +
			"Первый, кто соберёт три знака в ряд (по горизонтали, вертикали или диагонали), побеждает.\n" +
			"Если все клетки заполнены и ряда нет, получается ничья.",
	}
}

func (TicTacToe) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) != 2 {
		return nil, fmt.Errorf("tictactoe requires 2 players")
	}
	return &tttMatch{
		board:   [9]string{"1", "2", "3", "4", "5", "6", "7", "8", "9"},
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		marks:   map[string]string{playerIDs[0]: "X", playerIDs[1]: "O"},
		turn:    0,
	}, nil
}

type tttMatch struct {
	board   [9]string
	players []string
	names   map[string]string
	marks   map[string]string
	turn    int
	winner  string
	draw    bool
}

func (m *tttMatch) ActivePlayer() string {
	if m.IsOver() {
		return ""
	}
	return m.players[m.turn%2]
}

func (m *tttMatch) IsOver() bool { return m.winner != "" || m.draw }

func (m *tttMatch) HandleMove(playerID, move string) error {
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}
	move = strings.TrimSpace(move)
	pos := -1
	if len(move) == 1 && move[0] >= '1' && move[0] <= '9' {
		pos = int(move[0] - '1')
	}
	if pos < 0 {
		return fmt.Errorf("enter a cell number from 1 to 9")
	}
	if m.board[pos] == "X" || m.board[pos] == "O" {
		return fmt.Errorf("cell is already taken")
	}
	m.board[pos] = m.marks[playerID]
	if w := m.checkWinner(); w != "" {
		m.winner = w
		return nil
	}
	full := true
	for i := 0; i < 9; i++ {
		if m.board[i] != "X" && m.board[i] != "O" {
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

func (m *tttMatch) checkWinner() string {
	lines := [][3]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}
	for _, l := range lines {
		a, b, c := m.board[l[0]], m.board[l[1]], m.board[l[2]]
		if a == b && b == c {
			for _, p := range m.players {
				if m.marks[p] == a {
					return p
				}
			}
		}
	}
	return ""
}

func (m *tttMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	name := func(id string) string { return displayName(m.names, id) }
	board := []string{
		fmt.Sprintf(" %s | %s | %s ", m.board[0], m.board[1], m.board[2]),
		"---+---+---",
		fmt.Sprintf(" %s | %s | %s ", m.board[3], m.board[4], m.board[5]),
		"---+---+---",
		fmt.Sprintf(" %s | %s | %s ", m.board[6], m.board[7], m.board[8]),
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
			prompt = "1-9"
		} else {
			prompt = i18n.T(lang, i18n.WaitingTurn)
		}
	}
	log := []string{
		fmt.Sprintf("X: %s", name(m.players[0])),
		fmt.Sprintf("O: %s", name(m.players[1])),
	}
	return protocol.GameState{
		GameID:     "tictactoe",
		GameName:   TicTacToe{}.Info().Name(lang),
		Board:      board,
		StatusLine: status,
		Prompt:     prompt,
		YourTurn:   yourTurn,
		GameOver:   m.IsOver(),
		Winner:     m.winner,
		Log:        log,
		ActiveID:   m.ActivePlayer(),
	}
}

func copyNames(src map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range src {
		out[k] = v
	}
	return out
}

func displayName(names map[string]string, id string) string {
	if n, ok := names[id]; ok && n != "" {
		return n
	}
	if len(id) > 6 {
		return id[:6]
	}
	return id
}
