package game

import (
	"fmt"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Chess struct{}

const chessRulesEN = "Players: 2. White moves first.\n\n" +
	"Pieces (uppercase = white, lowercase = black):\n" +
	"K king: moves one square in any direction.\n" +
	"Q queen: moves any distance along ranks, files, or diagonals.\n" +
	"R rook: moves any distance along ranks or files.\n" +
	"B bishop: moves any distance along diagonals.\n" +
	"N knight: moves in an L shape (two squares in one direction and one perpendicular), can jump over pieces.\n" +
	"P pawn: moves one square forward; from its starting rank it may move two squares; captures diagonally.\n\n" +
	"Enter a move as two squares, for example: e2 e4. Castling is entered as king move (e1 g1 or e1 c1).\n" +
	"Capturing the opponent king ends the game. Draws from repetition and fifty-move rule are not implemented."

const chessRulesRU = "Игроков: 2. Белые ходят первыми.\n\n" +
	"Фигуры (заглавные = белые, строчные = чёрные):\n" +
	"K король: ходит на одну клетку в любом направлении.\n" +
	"Q ферзь: ходит на любое расстояние по горизонтали, вертикали или диагонали.\n" +
	"R ладья: ходит на любое расстояние по горизонтали или вертикали.\n" +
	"B слон: ходит на любое расстояние по диагонали.\n" +
	"N конь: ходит буквой Г (две клетки в одну сторону и одна в перпендикулярную), может перепрыгивать через фигуры.\n" +
	"P пешка: ходит на одну клетку вперёд; с начальной позиции может на две; берёт по диагонали.\n\n" +
	"Ход вводится двумя клетками, например: e2 e4. Рокировка вводится ходом короля (e1 g1 или e1 c1).\n" +
	"Взятие короля противника завершает игру. Ничьи по повторам и правилу 50 ходов не реализованы."

func (Chess) Info() Info {
	return Info{
		ID:         "chess",
		MinPlayers: 2,
		MaxPlayers: 2,
		NameEN:     "Chess (ASCII)",
		NameRU:     "Шахматы (ASCII)",
		RulesEN:    chessRulesEN,
		RulesRU:    chessRulesRU,
	}
}

func (Chess) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) != 2 {
		return nil, fmt.Errorf("chess requires 2 players")
	}
	m := &chessMatch{
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		board: [8][8]string{
			{"r", "n", "b", "q", "k", "b", "n", "r"},
			{"p", "p", "p", "p", "p", "p", "p", "p"},
			{" ", " ", " ", " ", " ", " ", " ", " "},
			{" ", " ", " ", " ", " ", " ", " ", " "},
			{" ", " ", " ", " ", " ", " ", " ", " "},
			{" ", " ", " ", " ", " ", " ", " ", " "},
			{"P", "P", "P", "P", "P", "P", "P", "P"},
			{"R", "N", "B", "Q", "K", "B", "N", "R"},
		},
		turn: 0,
	}
	return m, nil
}

type chessMatch struct {
	board   [8][8]string
	players []string
	names   map[string]string
	turn    int
	winner  string
	log     []string
}

func (m *chessMatch) whiteID() string  { return m.players[0] }
func (m *chessMatch) blackID() string  { return m.players[1] }
func (m *chessMatch) ActivePlayer() string {
	if m.IsOver() {
		return ""
	}
	if m.turn%2 == 0 {
		return m.whiteID()
	}
	return m.blackID()
}

func (m *chessMatch) IsOver() bool { return m.winner != "" }

func isWhite(p string) bool { return len(p) == 1 && p[0] >= 'A' && p[0] <= 'Z' }
func isBlack(p string) bool { return len(p) == 1 && p[0] >= 'a' && p[0] <= 'z' }
func sameColor(a, b string) bool {
	if b == " " {
		return false
	}
	return (isWhite(a) && isWhite(b)) || (isBlack(a) && isBlack(b))
}

func (m *chessMatch) HandleMove(playerID, move string) error {
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}
	parts := strings.Fields(strings.TrimSpace(move))
	if len(parts) != 2 {
		return fmt.Errorf("use format: e2 e4")
	}
	from, ok1 := chessSquare(parts[0])
	to, ok2 := chessSquare(parts[1])
	if !ok1 || !ok2 {
		return fmt.Errorf("invalid square (use a1-h8)")
	}
	piece := m.board[from.r][from.c]
	if piece == " " {
		return fmt.Errorf("no piece on the starting square")
	}
	capturedPiece := m.board[to.r][to.c]
	whiteTurn := m.turn%2 == 0
	if (whiteTurn && !isWhite(piece)) || (!whiteTurn && !isBlack(piece)) {
		return fmt.Errorf("that is not your piece")
	}
	if sameColor(piece, m.board[to.r][to.c]) {
		return fmt.Errorf("target square is occupied by your piece")
	}
	if !m.pseudoLegal(from, to, piece) {
		return fmt.Errorf("illegal move for that piece")
	}
	if m.isCastle(from, to, piece) && !m.canCastle(from, to, piece) {
		return fmt.Errorf("castling not allowed")
	}
	m.board[to.r][to.c] = piece
	m.board[from.r][from.c] = " "
	if m.isCastle(from, to, piece) {
		if to.c == 6 {
			m.board[to.r][5] = m.board[to.r][7]
			m.board[to.r][7] = " "
		} else {
			m.board[to.r][3] = m.board[to.r][0]
			m.board[to.r][0] = " "
		}
	}
	if strings.ToLower(piece) == "p" && (to.r == 0 || to.r == 7) {
		if isWhite(piece) {
			m.board[to.r][to.c] = "Q"
		} else {
			m.board[to.r][to.c] = "q"
		}
	}
	captured := "-"
	if capturedPiece != " " {
		captured = "x"
	}
	m.log = append(m.log, fmt.Sprintf("%s: %s%s%s", displayName(m.names, playerID), parts[0], captured, parts[1]))
	if len(m.log) > 8 {
		m.log = m.log[len(m.log)-8:]
	}
	if strings.ToLower(capturedPiece) == "k" {
		m.winner = playerID
		return nil
	}
	m.turn++
	return nil
}

type chessPos struct{ r, c int }

func chessSquare(s string) (chessPos, bool) {
	if len(s) != 2 {
		return chessPos{}, false
	}
	c := int(s[0] - 'a')
	r := 8 - int(s[1]-'0')
	pos := chessPos{r: r, c: c}
	if c < 0 || c >= 8 || r < 0 || r >= 8 {
		return chessPos{}, false
	}
	return pos, true
}


func (m *chessMatch) pseudoLegal(from, to chessPos, piece string) bool {
	dr, dc := to.r-from.r, to.c-from.c
	switch strings.ToLower(piece) {
	case "k":
		if (abs(dr) <= 1 && abs(dc) <= 1 && (dr != 0 || dc != 0)) || (from.r == to.r && abs(dc) == 2) {
			return true
		}
	case "q":
		return m.lineClear(from, to, dr, dc)
	case "r":
		if dr == 0 || dc == 0 {
			return m.lineClear(from, to, dr, dc)
		}
	case "b":
		if abs(dr) == abs(dc) {
			return m.lineClear(from, to, dr, dc)
		}
	case "n":
		return (abs(dr) == 2 && abs(dc) == 1) || (abs(dr) == 1 && abs(dc) == 2)
	case "p":
		dir := -1
		startRow := 6
		if isBlack(piece) {
			dir = 1
			startRow = 1
		}
		if dc == 0 && dr == dir && m.board[to.r][to.c] == " " {
			return true
		}
		if dc == 0 && dr == 2*dir && from.r == startRow && m.board[from.r+dir][from.c] == " " && m.board[to.r][to.c] == " " {
			return true
		}
		if abs(dc) == 1 && dr == dir && m.board[to.r][to.c] != " " && !sameColor(piece, m.board[to.r][to.c]) {
			return true
		}
	}
	return false
}

func (m *chessMatch) lineClear(from, to chessPos, dr, dc int) bool {
	sr, sc := sign(dr), sign(dc)
	if dr != 0 && dc != 0 && abs(dr) != abs(dc) {
		return false
	}
	if dr != 0 && dc != 0 {
		for r, c := from.r+sr, from.c+sc; r != to.r || c != to.c; r, c = r+sr, c+sc {
			if m.board[r][c] != " " {
				return false
			}
		}
		return true
	}
	if dr != 0 {
		for r := from.r + sr; r != to.r; r += sr {
			if m.board[r][from.c] != " " {
				return false
			}
		}
		return true
	}
	for c := from.c + sc; c != to.c; c += sc {
		if m.board[from.r][c] != " " {
			return false
		}
	}
	return true
}

func (m *chessMatch) isCastle(from, to chessPos, piece string) bool {
	return strings.ToLower(piece) == "k" && from.r == to.r && abs(to.c-from.c) == 2
}

func (m *chessMatch) canCastle(from, to chessPos, piece string) bool {
	row := from.r
	if from.r != 0 && from.r != 7 {
		return false
	}
	empty := func(c int) bool { return m.board[row][c] == " " }
	if to.c > from.c {
		return empty(5) && empty(6) && m.board[row][7] == strings.ToUpper(piece[0:1])+""
	}
	return empty(1) && empty(2) && empty(3) && m.board[row][0] == strings.ToUpper(piece[0:1])+""
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	if n > 0 {
		return 1
	}
	if n < 0 {
		return -1
	}
	return 0
}

func (m *chessMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	name := func(id string) string { return displayName(m.names, id) }
	board := []string{"    a b c d e f g h", "  +-----------------+"}
	for r := 0; r < 8; r++ {
		row := fmt.Sprintf("%d | ", 8-r)
		for c := 0; c < 8; c++ {
			row += m.board[r][c] + " "
		}
		row += fmt.Sprintf("| %d", 8-r)
		board = append(board, row)
	}
	board = append(board, "  +-----------------+")
	board = append(board, "    a b c d e f g h")
	status := ""
	prompt := ""
	yourTurn := playerID == m.ActivePlayer()
	if m.winner != "" {
		status = i18n.T(lang, i18n.Winner) + ": " + name(m.winner)
	} else {
		color := "White"
		if lang == i18n.RU {
			color = "Белые"
		}
		if m.turn%2 == 1 {
			color = "Black"
			if lang == i18n.RU {
				color = "Чёрные"
			}
		}
		status = i18n.T(lang, i18n.YourTurn) + ": " + color
		if yourTurn {
			prompt = "e2 e4"
		} else {
			prompt = i18n.T(lang, i18n.WaitingTurn)
		}
	}
	return protocol.GameState{
		GameID:     "chess",
		GameName:   Chess{}.Info().Name(lang),
		Board:      board,
		StatusLine: status,
		Prompt:     prompt,
		YourTurn:   yourTurn,
		GameOver:   m.IsOver(),
		Winner:     m.winner,
		Log:        append([]string{}, m.log...),
		ActiveID:   m.ActivePlayer(),
	}
}
