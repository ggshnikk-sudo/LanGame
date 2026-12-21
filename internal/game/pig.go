package game

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Pig struct{}

func (Pig) Info() Info {
	return Info{
		ID:         "pig",
		MinPlayers: 2,
		MaxPlayers: 6,
		NameEN:     "Pig (Dice)",
		NameRU:     "Свинья (кости)",
		RulesEN: "Players take turns rolling one six-sided die.\n" +
			"On your turn choose: roll or hold.\n" +
			"Roll: if you get 2-6, it is added to your turn points and you may continue. If you get 1, you lose turn points and your turn ends.\n" +
			"Hold: add your turn points to your total score and end your turn.\n" +
			"The first player to reach 100 points wins.\n" +
			"Players: 2-6.",
		RulesRU: "Игроки по очереди бросают один шестигранный кубик.\n" +
			"В свой ход выберите: roll (бросить) или hold (пас).\n" +
			"Бросок: если выпало 2-6, это добавляется к очкам хода и можно продолжать. Если выпало 1, очки хода сгорают и ход заканчивается.\n" +
			"Пас: очки хода добавляются к общему счёту, ход заканчивается.\n" +
			"Первый, кто наберёт 100 очков, побеждает.\n" +
			"Игроков: 2-6.",
	}
}

func (Pig) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if len(playerIDs) < 2 || len(playerIDs) > 6 {
		return nil, fmt.Errorf("pig requires 2-6 players")
	}
	m := &pigMatch{
		players: append([]string{}, playerIDs...),
		names:   copyNames(names),
		scores:  map[string]int{},
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	for _, id := range playerIDs {
		m.scores[id] = 0
	}
	return m, nil
}

type pigMatch struct {
	players   []string
	names     map[string]string
	scores    map[string]int
	turn      int
	turnPts   int
	lastRoll  int
	winner    string
	log       []string
	rng       *rand.Rand
}

func (m *pigMatch) ActivePlayer() string {
	if m.IsOver() {
		return ""
	}
	return m.players[m.turn%len(m.players)]
}

func (m *pigMatch) IsOver() bool { return m.winner != "" }

func (m *pigMatch) HandleMove(playerID, move string) error {
	if m.IsOver() {
		return fmt.Errorf("game is over")
	}
	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}
	move = strings.ToLower(strings.TrimSpace(move))
	name := displayName(m.names, playerID)
	switch move {
	case "roll", "r", "бросок", "б":
		roll := m.rng.Intn(6) + 1
		m.lastRoll = roll
		if roll == 1 {
			m.log = append(m.log, fmt.Sprintf("%s: rolled 1 (bust)", name))
			m.turnPts = 0
			m.turn++
		} else {
			m.turnPts += roll
			m.log = append(m.log, fmt.Sprintf("%s: rolled %d (+%d)", name, roll, m.turnPts))
		}
	case "hold", "h", "пас", "п":
		m.scores[playerID] += m.turnPts
		m.log = append(m.log, fmt.Sprintf("%s: hold (+%d, total %d)", name, m.turnPts, m.scores[playerID]))
		m.turnPts = 0
		m.lastRoll = 0
		if m.scores[playerID] >= 100 {
			m.winner = playerID
			return nil
		}
		m.turn++
	default:
		return fmt.Errorf("use 'roll' or 'hold'")
	}
	if len(m.log) > 8 {
		m.log = m.log[len(m.log)-8:]
	}
	return nil
}

func (m *pigMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	name := func(id string) string { return displayName(m.names, id) }
	board := []string{}
	for _, id := range m.players {
		marker := "  "
		if id == m.ActivePlayer() && !m.IsOver() {
			marker = "> "
		}
		board = append(board, fmt.Sprintf("%s%s: %d", marker, name(id), m.scores[id]))
	}
	board = append(board, "")
	if lang == i18n.RU {
		board = append(board, fmt.Sprintf("Очки хода: %d", m.turnPts))
		if m.lastRoll > 0 {
			board = append(board, fmt.Sprintf("Последний бросок: %d", m.lastRoll))
		}
	} else {
		board = append(board, fmt.Sprintf("Turn points: %d", m.turnPts))
		if m.lastRoll > 0 {
			board = append(board, fmt.Sprintf("Last roll: %d", m.lastRoll))
		}
	}
	status := ""
	prompt := ""
	yourTurn := playerID == m.ActivePlayer()
	if m.winner != "" {
		status = fmt.Sprintf("%s: %s (%d)", i18n.T(lang, i18n.Winner), name(m.winner), m.scores[m.winner])
	} else {
		status = fmt.Sprintf("%s: %s", i18n.T(lang, i18n.YourTurn), name(m.ActivePlayer()))
		if yourTurn {
			if lang == i18n.RU {
				prompt = "roll (бросок) / hold (пас)"
			} else {
				prompt = "roll / hold"
			}
		} else {
			prompt = i18n.T(lang, i18n.WaitingTurn)
		}
	}
	return protocol.GameState{
		GameID:     "pig",
		GameName:   Pig{}.Info().Name(lang),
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
