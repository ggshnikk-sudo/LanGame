package game

import (
	"fmt"
	"strconv"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Nim struct{}

func (Nim) Info() Info {
	return Info{
		ID:         "nim",
		MinPlayers: 2,
		MaxPlayers: 4,
		NameEN:     "Nim",
		NameRU:     "Ним",
		RulesEN: "There are several heaps with stones.\n" +
			"On your turn take one or more stones from exactly one heap.\n" +
			"Enter your move as: heap count (for example: 2 3 means take 3 stones from heap 2).\n" +
			"The player who takes the last stone wins.\n" +
			"Players: 2-4.",
		RulesRU: "На столе несколько куч с камнями.\n" +
			"В свой ход возьмите один или несколько камней ровно из одной кучи.\n" +
			"Введите ход в формате: куча количество (например: 2 3 — взять 3 камня из кучи 2).\n" +
			"Игрок, который забирает последний камень, побеждает.\n" +
			"Игроков: 2-4.",
	}
}

func (Nim) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) < 2 || len(playerIDs) > 4 {
		return nil, fmt.Errorf("nim requires 2-4 players")
	}
	return &nimMatch{
		heaps:   []int{3, 5, 7},
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		turn:    0,
		log:     []string{},
	}, nil
}

type nimMatch struct {
	heaps   []int
	players []string
	names   map[string]string
	turn    int
	winner  string
	log     []string
}

func (m *nimMatch) ActivePlayer() string {
	if m.IsOver() {
		return ""
	}
	return m.players[m.turn%len(m.players)]
}

func (m *nimMatch) IsOver() bool { return m.winner != "" }

func (m *nimMatch) HandleMove(playerID, move string) error {
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}
	parts := strings.Fields(strings.TrimSpace(move))
	if len(parts) != 2 {
		return fmt.Errorf("use format: heap count (example: 2 3)")
	}
	heapIdx, err1 := strconv.Atoi(parts[0])
	count, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return fmt.Errorf("heap and count must be numbers")
	}
	heapIdx--
	if heapIdx < 0 || heapIdx >= len(m.heaps) {
		return fmt.Errorf("heap number out of range")
	}
	if count < 1 {
		return fmt.Errorf("count must be at least 1")
	}
	if count > m.heaps[heapIdx] {
		return fmt.Errorf("not enough stones in that heap")
	}
	m.heaps[heapIdx] -= count
	m.log = append(m.log, fmt.Sprintf("%s: heap %d -%d", displayName(m.names, playerID), heapIdx+1, count))
	if m.total() == 0 {
		m.winner = playerID
		return nil
	}
	m.turn++
	return nil
}

func (m *nimMatch) total() int {
	s := 0
	for _, h := range m.heaps {
		s += h
	}
	return s
}

func (m *nimMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	name := func(id string) string { return displayName(m.names, id) }
	board := []string{}
	for i, h := range m.heaps {
		stones := strings.Repeat("● ", h)
		if h == 0 {
			stones = "(empty)"
			if lang == i18n.RU {
				stones = "(пусто)"
			}
		}
		board = append(board, fmt.Sprintf("%d: %s (%d)", i+1, stones, h))
	}
	status := ""
	prompt := ""
	yourTurn := playerID == m.ActivePlayer()
	if m.winner != "" {
		status = fmt.Sprintf("%s: %s", i18n.T(lang, i18n.Winner), name(m.winner))
	} else {
		status = fmt.Sprintf("%s: %s", i18n.T(lang, i18n.YourTurn), name(m.ActivePlayer()))
		if yourTurn {
			if lang == i18n.RU {
				prompt = "куча количество (например 2 3)"
			} else {
				prompt = "heap count (for example 2 3)"
			}
		} else {
			prompt = i18n.T(lang, i18n.WaitingTurn)
		}
	}
	log := append([]string{}, m.log...)
	if len(log) > 6 {
		log = log[len(log)-6:]
	}
	return protocol.GameState{
		GameID:     "nim",
		GameName:   Nim{}.Info().Name(lang),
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
