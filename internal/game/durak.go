package game

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type DurakGame struct{}

func (DurakGame) Info() Info {
	return Info{ID: "durak", NameEN: "Durak", NameRU: "Дурак", MinPlayers: 2, MaxPlayers: 2,
		RulesEN: "Podkidnoy Durak (2 players). Setup: '36' or '52' (deck size).\nAttacker plays a card: type its number. First attack any card, next attacks must match ranks already on table. 'done' ends the bout (all must be beaten).\nDefender beats a card: type 'attack# card#' (e.g. '1 2' = beat table card 1 with your hand card 2). Higher same suit or trump beats. 'take' takes all table cards.\n6 cards each, trump is bottom card, lowest trump attacks first. Refill to 6 (attacker first). Empty hand after deck is gone wins. Last with cards is the durak.",
		RulesRU: "Подкидной дурак (2 игрока). В начале: '36' или '52' (размер колоды).\nАтакующий: введите номер карты, чтобы подкинуть. Первый заход — любая карта, дальше — только ранги, которые уже на столе. 'done' — завершить заход (если всё отбито).\nЗащищающийся: введите 'атака карта' (например '1 2' — отбить карту 1 на столе вашей картой 2). Бьёт старшая той же масти или козырь. 'take' — взять карты.\nПо 6 карт, козырь — нижняя карта колоды. Первым ходит младший козырь. Добор до 6 (сначала атакующий). Кто первым избавился от карт (колода пуста) — победил."}
}

type durakCard struct {
	suit string
	rank int
}

func (c durakCard) label() string {
	r := strconv.Itoa(c.rank)
	switch c.rank {
	case 11:
		r = "J"
	case 12:
		r = "Q"
	case 13:
		r = "K"
	case 14:
		r = "A"
	}
	return r + c.suit
}

type durakPair struct {
	a durakCard
	d *durakCard
}

type durakMatch struct {
	players   [2]string
	names     map[string]string
	hands     map[string][]durakCard
	deck      []durakCard
	trump     string
	table     []durakPair
	phase     string // setup, attack, defend, over
	attacker  int
	attacks   int
	boutLimit int
	over      bool
	winner    string
	log       []string
	mode      string
}

func buildDurakDeck(mode string) []durakCard {
	minRank := 6
	if mode == "52" {
		minRank = 2
	}
	suits := []string{"♠", "♥", "♦", "♣"}
	deck := []durakCard{}
	for _, s := range suits {
		for r := minRank; r <= 14; r++ {
			deck = append(deck, durakCard{suit: s, rank: r})
		}
	}
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

func (DurakGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(DurakGame{}, len(playerIDs)); err != nil {
		return nil, err
	}
	m := &durakMatch{names: names, hands: map[string][]durakCard{}, phase: "setup", mode: "36"}
	copy(m.players[:], playerIDs)
	m.log = append(m.log, "Durak: choose deck '36' or '52' / Дурак: выберите колоду '36' или '52'")
	return m, nil
}

func (m *durakMatch) ActivePlayer() string {
	if m.over || m.phase == "setup" {
		if m.phase == "setup" {
			return m.players[0]
		}
		return ""
	}
	if m.phase == "attack" {
		return m.players[m.attacker]
	}
	return m.players[1-m.attacker]
}
func (m *durakMatch) IsOver() bool { return m.over }
func (m *durakMatch) defender() string { return m.players[1-m.attacker] }
func (m *durakMatch) attackerID() string { return m.players[m.attacker] }

func (m *durakMatch) isTrump(c durakCard) bool { return c.suit == m.trump }
func (m *durakMatch) beats(def, atk durakCard) bool {
	if def.suit == atk.suit && def.rank > atk.rank {
		return true
	}
	if m.isTrump(def) && !m.isTrump(atk) {
		return true
	}
	return false
}

func (m *durakMatch) sortHand(pid string) {
	hand := m.hands[pid]
	sort.Slice(hand, func(i, j int) bool {
		a, b := hand[i], hand[j]
		ta, tb := m.isTrump(a), m.isTrump(b)
		if ta != tb {
			return !ta
		}
		if a.suit != b.suit {
			return a.suit < b.suit
		}
		return a.rank < b.rank
	})
}

func (m *durakMatch) deal() {
	m.deck = buildDurakDeck(m.mode)
	for _, p := range m.players {
		m.hands[p] = []durakCard{}
	}
	for i := 0; i < 6; i++ {
		for _, p := range m.players {
			if len(m.deck) == 0 {
				break
			}
			m.hands[p] = append(m.hands[p], m.deck[0])
			m.deck = m.deck[1:]
		}
	}
	if len(m.deck) > 0 {
		m.trump = m.deck[len(m.deck)-1].suit
	} else {
		// no deck left, trump from last dealt - rare
		m.trump = m.hands[m.players[1]][len(m.hands[m.players[1]])-1].suit
	}
	for _, p := range m.players {
		m.sortHand(p)
	}
	// lowest trump attacks first
	m.attacker = 0
	best := 999
	for pi, p := range m.players {
		for _, c := range m.hands[p] {
			if m.isTrump(c) && c.rank < best {
				best = c.rank
				m.attacker = pi
			}
		}
	}
	m.phase = "attack"
	m.attacks = 0
	m.boutLimit = minInt(6, len(m.hands[m.defender()]))
	m.log = append(m.log, fmt.Sprintf("Trump: %s. Attacker: %s", m.trump, m.name(m.attackerID())))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (m *durakMatch) name(pid string) string {
	n := m.names[pid]
	if n == "" {
		return pid
	}
	return n
}
func (m *durakMatch) addLog(s string) {
	m.log = append([]string{s}, m.log...)
	if len(m.log) > 10 {
		m.log = m.log[:10]
	}
}

func (m *durakMatch) tableRanks() map[int]bool {
	r := map[int]bool{}
	for _, p := range m.table {
		r[p.a.rank] = true
		if p.d != nil {
			r[p.d.rank] = true
		}
	}
	return r
}
func (m *durakMatch) unbeatenCount() int {
	n := 0
	for _, p := range m.table {
		if p.d == nil {
			n++
		}
	}
	return n
}

func (m *durakMatch) refill() {
	order := []string{m.attackerID(), m.defender()}
	for _, p := range order {
		for len(m.hands[p]) < 6 && len(m.deck) > 0 {
			m.hands[p] = append(m.hands[p], m.deck[0])
			m.deck = m.deck[1:]
		}
		m.sortHand(p)
	}
}

func (m *durakMatch) checkEnd() bool {
	if len(m.deck) > 0 {
		return false
	}
	aEmpty := len(m.hands[m.attackerID()]) == 0
	dEmpty := len(m.hands[m.defender()]) == 0
	if aEmpty && dEmpty {
		m.over = true
		m.winner = ""
		m.addLog("Draw / Ничья")
		return true
	}
	if aEmpty {
		m.over = true
		m.winner = m.attackerID()
		m.addLog(m.name(m.winner) + " wins")
		return true
	}
	if dEmpty {
		m.over = true
		m.winner = m.defender()
		m.addLog(m.name(m.winner) + " wins")
		return true
	}
	return false
}

func (m *durakMatch) endBout(taken bool) {
	if taken {
		def := m.defender()
		for _, p := range m.table {
			m.hands[def] = append(m.hands[def], p.a)
			if p.d != nil {
				m.hands[def] = append(m.hands[def], *p.d)
			}
		}
		m.sortHand(def)
		m.addLog(m.name(def) + " takes")
	} else {
		m.addLog("Bout defended / Отбито")
	}
	m.table = nil
	m.refill()
	if m.checkEnd() {
		return
	}
	if !taken {
		m.attacker = 1 - m.attacker
	}
	m.phase = "attack"
	m.attacks = 0
	m.boutLimit = minInt(6, len(m.hands[m.defender()]))
}

func (m *durakMatch) HandleMove(playerID, move string) error {
	if m.over {
		return fmt.Errorf("game is over")
	}
	raw := strings.TrimSpace(move)
	parts := strings.Fields(strings.ToLower(raw))
	if len(parts) == 0 {
		return fmt.Errorf("empty move")
	}

	if m.phase == "setup" {
		if playerID != m.players[0] {
			return fmt.Errorf("only host can choose deck")
		}
		switch parts[0] {
		case "36", "52":
			m.mode = parts[0]
		case "mode":
			if len(parts) < 2 || (parts[1] != "36" && parts[1] != "52") {
				return fmt.Errorf("use: 36 or 52")
			}
			m.mode = parts[1]
		default:
			return fmt.Errorf("choose deck: 36 or 52")
		}
		m.deal()
		return nil
	}

	if playerID != m.ActivePlayer() {
		return fmt.Errorf("not your turn")
	}

	// defend phase
	if m.phase == "defend" {
		if parts[0] == "take" || parts[0] == "взять" {
			m.endBout(true)
			return nil
		}
		// accept "beat 1 2" or "1 2" (attackIndex handIndex)
		nums := []int{}
		for _, p := range parts {
			if n, err := strconv.Atoi(p); err == nil {
				nums = append(nums, n)
			}
		}
		// also allow "b 1 2"
		if len(nums) < 2 {
			return fmt.Errorf("use: <attack#> <your card#> to beat, or 'take'")
		}
		ai, hi := nums[0], nums[1]
		if ai < 1 || ai > len(m.table) || m.table[ai-1].d != nil {
			return fmt.Errorf("bad attack card")
		}
		if hi < 1 || hi > len(m.hands[playerID]) {
			return fmt.Errorf("bad hand card")
		}
		atk := m.table[ai-1].a
		def := m.hands[playerID][hi-1]
		if !m.beats(def, atk) {
			return fmt.Errorf("this card doesn't beat %s", atk.label())
		}
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:hi-1], hand[hi:]...)
		m.table[ai-1].d = &def
		m.addLog(m.name(playerID) + " beats " + atk.label() + " with " + def.label())
		// all beaten?
		if m.unbeatenCount() == 0 {
			m.phase = "attack"
			// attacker may add more or done
			if m.attacks >= m.boutLimit || len(m.hands[m.attackerID()]) == 0 {
				m.endBout(false)
			}
		}
		return nil
	}

	// attack phase
	if parts[0] == "done" || parts[0] == "pass" || parts[0] == "бито" {
		if len(m.table) == 0 {
			return fmt.Errorf("you must play a card first")
		}
		if m.unbeatenCount() > 0 {
			return fmt.Errorf("there are unbeaten cards")
		}
		m.endBout(false)
		return nil
	}
	// play card by number
	nums := []int{}
	for _, p := range parts {
		if n, err := strconv.Atoi(p); err == nil {
			nums = append(nums, n)
		}
	}
	if len(nums) == 0 {
		return fmt.Errorf("type card number to attack, or 'done'")
	}
	hi := nums[0]
	if hi < 1 || hi > len(m.hands[playerID]) {
		return fmt.Errorf("bad card number")
	}
	c := m.hands[playerID][hi-1]
	if len(m.table) > 0 {
		ranks := m.tableRanks()
		if !ranks[c.rank] {
			return fmt.Errorf("you can only throw ranks already on the table")
		}
	}
	if m.attacks >= m.boutLimit {
		return fmt.Errorf("no more cards can be thrown in this bout")
	}
	// defender must have cards to defend
	if len(m.table) > 0 && m.unbeatenCount() >= len(m.hands[m.defender()]) {
		return fmt.Errorf("defender has no cards left to defend")
	}
	hand := m.hands[playerID]
	m.hands[playerID] = append(hand[:hi-1], hand[hi:]...)
	m.table = append(m.table, durakPair{a: c})
	m.attacks++
	m.addLog(m.name(playerID) + " plays " + c.label())
	m.phase = "defend"
	return nil
}

func (m *durakMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	board := []string{}
	if m.phase == "setup" {
		if lang == i18n.RU {
			board = append(board, "Дурак: выберите колоду — 36 или 52")
		} else {
			board = append(board, "Durak: choose deck — 36 or 52")
		}
	} else {
		if lang == i18n.RU {
			board = append(board, fmt.Sprintf("Козырь: %s | Колода: %d", m.trump, len(m.deck)))
		} else {
			board = append(board, fmt.Sprintf("Trump: %s | Deck: %d", m.trump, len(m.deck)))
		}
		board = append(board, "")
		// table
		if len(m.table) == 0 {
			if lang == i18n.RU {
				board = append(board, "Стол: пусто")
			} else {
				board = append(board, "Table: empty")
			}
		} else {
			if lang == i18n.RU {
				board = append(board, "Стол:")
			} else {
				board = append(board, "Table:")
			}
			for i, p := range m.table {
				def := "..."
				if p.d != nil {
					def = p.d.label()
				}
				board = append(board, fmt.Sprintf("  %d) %s  <-  %s", i+1, p.a.label(), def))
			}
		}
		board = append(board, "")
		for _, p := range m.players {
			name := m.name(p)
			mark := "  "
			if p == m.ActivePlayer() {
				mark = "> "
			}
			role := ""
			if p == m.attackerID() {
				if lang == i18n.RU {
					role = " (атакует)"
				} else {
					role = " (attacker)"
				}
			} else {
				if lang == i18n.RU {
					role = " (защищается)"
				} else {
					role = " (defender)"
				}
			}
			if lang == i18n.RU {
				board = append(board, fmt.Sprintf("%s%s%s: %d карт", mark, name, role, len(m.hands[p])))
			} else {
				board = append(board, fmt.Sprintf("%s%s%s: %d cards", mark, name, role, len(m.hands[p])))
			}
		}
		board = append(board, "")
		hand := m.hands[playerID]
		if lang == i18n.RU {
			board = append(board, "Ваша рука:")
		} else {
			board = append(board, "Your hand:")
		}
		cells := []string{}
		for i, c := range hand {
			cells = append(cells, fmt.Sprintf("%d:%s", i+1, c.label()))
		}
		board = append(board, strings.Join(cells, "  "))
	}

	status := ""
	if m.over {
		if m.winner == "" {
			if lang == i18n.RU {
				status = "Ничья!"
			} else {
				status = "Draw!"
			}
		} else {
			w := m.name(m.winner)
			if lang == i18n.RU {
				status = "Игра окончена. Победитель: " + w
			} else {
				status = "Game over. Winner: " + w
			}
		}
	} else if m.phase == "setup" {
		if lang == i18n.RU {
			status = "Выберите колоду: 36 или 52"
		} else {
			status = "Choose deck: 36 or 52"
		}
	} else if m.ActivePlayer() == playerID {
		if m.phase == "attack" {
			if len(m.table) == 0 {
				if lang == i18n.RU {
					status = "Ваш ход: введите номер карты для атаки"
				} else {
					status = "Your turn: type a card number to attack"
				}
			} else {
				if lang == i18n.RU {
					status = "Подкиньте карту (номер) или 'done'"
				} else {
					status = "Throw in a card (number) or 'done'"
				}
			}
		} else {
			if lang == i18n.RU {
				status = "Защита: введите 'атака карта' (напр. 1 2) или 'take'"
			} else {
				status = "Defend: type 'attack# card#' (e.g. 1 2) or 'take'"
			}
		}
	} else {
		n := m.name(m.ActivePlayer())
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
