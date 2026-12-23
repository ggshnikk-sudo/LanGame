package game

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type LiarsDeckGame struct{}

func (LiarsDeckGame) Info() Info {
	return Info{ID: "liarsdeck", NameEN: "Liar's Deck", NameRU: "Колода лжеца", MinPlayers: 2, MaxPlayers: 4,
		RulesEN: "Bluff card game (2-4). Deck: 5 Kings, 5 Queens, 5 Aces, 5 Jokers. Each player gets 5 cards. Target cycles: King -> Queen -> Ace -> Joker.\nYour turn: type a card number to play it face down as the target (bluff allowed), or type 'call' to accuse the previous player.\nWhen called, the last card is revealed. Wrong claim -> liar pulls the trigger. True claim -> accuser pulls. Revolver: 1/6 chance to be out. Last survivor wins.",
		RulesRU: "Карточный блеф (2-4). Колода: 5 королей, 5 дам, 5 тузов, 5 джокеров. Каждому 5 карт. Цель по кругу: Король -> Дама -> Туз -> Джокер.\nХод: введите номер карты, чтобы сыграть её рубашкой вверх как цель (можно блефовать), или 'call' чтобы обвинить предыдущего.\nПри обвинении вскрывается последняя карта. Не совпала — лжец тянет курок. Совпала — курок тянет обвинитель. Шанс выбыть 1/6. Побеждает последний выживший."}
}

type ldCard string

const (
	ldK ldCard = "K"
	ldQ ldCard = "Q"
	ldA ldCard = "A"
	ldJ ldCard = "J"
)

func ldName(c ldCard, lang i18n.Lang) string {
	if lang == i18n.RU {
		switch c {
		case ldK:
			return "Король"
		case ldQ:
			return "Дама"
		case ldA:
			return "Туз"
		case ldJ:
			return "Джокер"
		}
	}
	switch c {
	case ldK:
		return "King"
	case ldQ:
		return "Queen"
	case ldA:
		return "Ace"
	case ldJ:
		return "Joker"
	}
	return string(c)
}
func ldShort(c ldCard) string { return string(c) }

type liarsDeckMatch struct {
	players    []string
	names      map[string]string
	alive      map[string]bool
	hands      map[string][]ldCard
	turn       int
	targetIdx  int
	lastPlayer string
	lastCard   ldCard
	lastClaim  ldCard
	pile       int
	over       bool
	winner     string
	log        []string
}

var ldTargets = []ldCard{ldK, ldQ, ldA, ldJ}

func (LiarsDeckGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(LiarsDeckGame{}, len(playerIDs)); err != nil {
		return nil, err
	}
	m := &liarsDeckMatch{players: append([]string{}, playerIDs...), names: names, alive: map[string]bool{}, hands: map[string][]ldCard{}, turn: 0, targetIdx: 0}
	deck := []ldCard{}
	for _, c := range ldTargets {
		for i := 0; i < 5; i++ {
			deck = append(deck, c)
		}
	}
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	for _, p := range m.players {
		m.alive[p] = true
		m.hands[p] = append([]ldCard{}, deck[:5]...)
		deck = deck[5:]
	}
	m.log = append(m.log, "Game started / Игра началась")
	return m, nil
}

func (m *liarsDeckMatch) ActivePlayer() string {
	if m.over {
		return ""
	}
	return m.players[m.turn]
}
func (m *liarsDeckMatch) IsOver() bool { return m.over }
func (m *liarsDeckMatch) aliveCount() int {
	n := 0
	for _, p := range m.players {
		if m.alive[p] {
			n++
		}
	}
	return n
}
func (m *liarsDeckMatch) nextAlive(from int) int {
	for i := 1; i <= len(m.players); i++ {
		j := (from + i) % len(m.players)
		if m.alive[m.players[j]] {
			return j
		}
	}
	return from
}
func (m *liarsDeckMatch) eliminate(pid string, lang i18n.Lang) string {
	if rand.Intn(6) == 0 {
		m.alive[pid] = false
		name := m.names[pid]
		if name == "" {
			name = pid
		}
		if m.aliveCount() <= 1 {
			m.over = true
			for _, p := range m.players {
				if m.alive[p] {
					m.winner = p
				}
			}
		}
		if lang == i18n.RU {
			return name + " выбыл! (выстрел)"
		}
		return name + " is out! (bang)"
	}
	name := m.names[pid]
	if name == "" {
		name = pid
	}
	if lang == i18n.RU {
		return name + " выжил (щелчок)."
	}
	return name + " survived (click)."
}

func (m *liarsDeckMatch) HandleMove(playerID, move string) error {
	if m.over {
		return fmt.Errorf("game is over")
	}
	if playerID != m.players[m.turn] {
		return fmt.Errorf("not your turn")
	}
	if !m.alive[playerID] {
		return fmt.Errorf("you are out")
	}
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(move)))
	if len(parts) == 0 {
		return fmt.Errorf("empty move")
	}
	lang := i18n.EN

	cmd := parts[0]
	if n, err := strconv.Atoi(cmd); err == nil {
		parts = []string{"play", strconv.Itoa(n)}
		cmd = "play"
	} else if cmd == "p" && len(parts) >= 2 {
		cmd = "play"
	}

	switch cmd {
	case "call", "c", "lie", "liar", "ложь", "неверю":
		if m.lastPlayer == "" || m.pile == 0 {
			return fmt.Errorf("nothing to call")
		}
		match := m.lastCard == m.lastClaim || m.lastCard == ldJ
		accuser := playerID
		liar := m.lastPlayer
		var punished string
		if match {
			punished = accuser
		} else {
			punished = liar
		}
		res := m.eliminate(punished, lang)
		whoA := m.names[accuser]
		if whoA == "" {
			whoA = accuser
		}
		whoL := m.names[liar]
		if whoL == "" {
			whoL = liar
		}
		m.log = append([]string{fmt.Sprintf("%s called %s. Card: %s (target %s). %s", whoA, whoL, ldShort(m.lastCard), ldShort(m.lastClaim), res)}, m.log...)
		m.pile = 0
		m.lastPlayer = ""
		m.lastCard = ""
		m.lastClaim = ""
		m.targetIdx = (m.targetIdx + 1) % 4
		if m.alive[punished] {
			m.turn = m.indexOf(punished)
		} else {
			m.turn = m.nextAlive(m.indexOf(punished))
		}
		m.advanceToPlayable()
	case "play":
		if len(parts) < 2 {
			return fmt.Errorf("type card number to play, or 'call'")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > len(m.hands[playerID]) {
			return fmt.Errorf("bad card number")
		}
		card := m.hands[playerID][n-1]
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:n-1], hand[n:]...)
		m.lastPlayer = playerID
		m.lastCard = card
		m.lastClaim = ldTargets[m.targetIdx]
		m.pile++
		who := m.names[playerID]
		if who == "" {
			who = playerID
		}
		m.log = append([]string{fmt.Sprintf("%s played 1 card as %s (pile %d)", who, ldShort(m.lastClaim), m.pile)}, m.log...)
		m.turn = m.nextAlive(m.turn)
		m.advanceToPlayable()
	default:
		return fmt.Errorf("type card number to play, or 'call'")
	}
	if len(m.log) > 8 {
		m.log = m.log[:8]
	}
	return nil
}

func (m *liarsDeckMatch) indexOf(pid string) int {
	for i, p := range m.players {
		if p == pid {
			return i
		}
	}
	return 0
}
func (m *liarsDeckMatch) advanceToPlayable() {
	for i := 0; i < len(m.players); i++ {
		p := m.players[m.turn]
		if m.alive[p] && len(m.hands[p]) > 0 {
			return
		}
		if m.alive[p] && len(m.hands[p]) == 0 {
			if m.pile == 0 {
				m.turn = m.nextAlive(m.turn)
				continue
			}
			return
		}
		m.turn = m.nextAlive(m.turn)
	}
}

func (m *liarsDeckMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	board := []string{}
	target := ldName(ldTargets[m.targetIdx], lang)
	if lang == i18n.RU {
		board = append(board, "Цель: "+target+" ("+ldShort(ldTargets[m.targetIdx])+")  |  Карт в стопке: "+strconv.Itoa(m.pile))
	} else {
		board = append(board, "Target: "+target+" ("+ldShort(ldTargets[m.targetIdx])+")  |  Pile: "+strconv.Itoa(m.pile))
	}
	board = append(board, "")
	for _, p := range m.players {
		name := m.names[p]
		if name == "" {
			name = p
		}
		mark := "  "
		if p == m.ActivePlayer() {
			mark = "> "
		}
		st := "alive"
		if !m.alive[p] {
			if lang == i18n.RU {
				st = "выбыл"
			} else {
				st = "out"
			}
		}
		handInfo := fmt.Sprintf("%d cards", len(m.hands[p]))
		if lang == i18n.RU {
			handInfo = fmt.Sprintf("%d карт", len(m.hands[p]))
		}
		board = append(board, fmt.Sprintf("%s%s: %s (%s)", mark, name, handInfo, st))
	}
	board = append(board, "")
	hand := m.hands[playerID]
	if len(hand) > 0 {
		if lang == i18n.RU {
			board = append(board, "Ваша рука:")
		} else {
			board = append(board, "Your hand:")
		}
		cells := []string{}
		for i, c := range hand {
			cells = append(cells, fmt.Sprintf("%d:%s", i+1, ldShort(c)))
		}
		board = append(board, strings.Join(cells, "  "))
	} else {
		if lang == i18n.RU {
			board = append(board, "Ваша рука пуста.")
		} else {
			board = append(board, "Your hand is empty.")
		}
	}
	status := ""
	if m.over {
		w := m.names[m.winner]
		if w == "" {
			w = m.winner
		}
		if lang == i18n.RU {
			status = "Игра окончена. Победитель: " + w
		} else {
			status = "Game over. Winner: " + w
		}
	} else if m.ActivePlayer() == playerID {
		if lang == i18n.RU {
			status = "Ваш ход: введите номер карты или 'call'"
		} else {
			status = "Your turn: type a card number to play, or 'call'"
		}
	} else {
		n := m.names[m.ActivePlayer()]
		if n == "" {
			n = m.ActivePlayer()
		}
		if lang == i18n.RU {
			status = "Ход: " + n
		} else {
			status = "Turn: " + n
		}
	}
	prompt := "move> "
	if lang == i18n.RU {
		prompt = "ход> "
	}
	return protocol.GameState{Board: board, StatusLine: status, Prompt: prompt, YourTurn: m.ActivePlayer() == playerID && !m.over, GameOver: m.over, Winner: m.winner, Log: append([]string{}, m.log...), ActiveID: m.ActivePlayer()}
}
