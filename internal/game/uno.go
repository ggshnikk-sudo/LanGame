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

type UNOGame struct{}

func (UNOGame) Info() Info {
	return Info{ID: "uno", NameEN: "UNO", NameRU: "UNO", MinPlayers: 2, MaxPlayers: 6,
		RulesEN: "Classic UNO (2-6). Match by color or value. Commands: 'play <n> [color]' (play card #n; wild/wild+4 need color: red/yellow/green/blue), 'draw', 'pass' (after draw). Action cards: Skip, Reverse, +2, Wild, Wild+4. You may also type just '3 red'. First to empty hand wins. Before the first move you can switch mode: 'mode classic' or 'mode flip'.",
		RulesRU: "Классическое UNO (2-6). Совпадение по цвету или значению. Команды: 'play <n> [цвет]' (сыграть карту №n; для wild/wild+4 укажите цвет: red/yellow/green/blue), 'draw', 'pass' (после добора). Карты действий: Skip, Reverse, +2, Wild, Wild+4. Можно коротко: '3 red'. Побеждает тот, кто первым избавится от карт. До первого хода можно сменить режим: 'mode classic' или 'mode flip'."}
}

type unoColor string
type unoVal string

type unoCard struct {
	c     unoColor
	v     unoVal
	sideB *unoCard
}

const (
	ur unoColor = "r"
	uy unoColor = "y"
	ug unoColor = "g"
	ub unoColor = "b"
	uw unoColor = "W"
	up unoColor = "p"
	ut unoColor = "t"
	uo unoColor = "o"
	uu unoColor = "u"
)

func unoColorName(c unoColor, lang i18n.Lang) string {
	m := map[unoColor][2]string{
		ur: {"red", "красный"}, uy: {"yellow", "жёлтый"}, ug: {"green", "зелёный"}, ub: {"blue", "синий"},
		uw: {"wild", "дикая"}, up: {"pink", "розовый"}, ut: {"teal", "бирюзовый"}, uo: {"orange", "оранжевый"}, uu: {"purple", "фиолетовый"},
	}
	p, ok := m[c]
	if !ok {
		return string(c)
	}
	if lang == i18n.RU {
		return p[1]
	}
	return p[0]
}

func unoParseColor(s string) (unoColor, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "r", "red", "к", "красный":
		return ur, true
	case "y", "yellow", "ж", "жёлтый", "желтый":
		return uy, true
	case "g", "green", "з", "зелёный", "зеленый":
		return ug, true
	case "b", "blue", "с", "синий":
		return ub, true
	case "p", "pink", "розовый":
		return up, true
	case "t", "teal", "бирюзовый":
		return ut, true
	case "o", "orange", "оранжевый":
		return uo, true
	case "u", "purple", "фиолетовый":
		return uu, true
	}
	return "", false
}

func (c unoCard) label() string {
	if c.c == uw {
		return string(c.v)
	}
	return fmt.Sprintf("%s%s", strings.ToUpper(string(c.c)), c.v)
}

type unoMatch struct {
	players []string
	names   map[string]string
	hands   map[string][]unoCard
	deck    []unoCard
	discard []unoCard
	turn    int
	dir     int
	top     unoCard
	chosen  unoColor
	over    bool
	winner  string
	log     []string
	mode    string
	side    string
	drawn   int
	setup   bool
}

func buildUnoClassic() []unoCard {
	d := []unoCard{}
	colors := []unoColor{ur, uy, ug, ub}
	for _, c := range colors {
		d = append(d, unoCard{c: c, v: "0"})
		for n := 1; n <= 9; n++ {
			v := unoVal(strconv.Itoa(n))
			d = append(d, unoCard{c: c, v: v}, unoCard{c: c, v: v})
		}
		for _, v := range []unoVal{"S", "R", "+2"} {
			d = append(d, unoCard{c: c, v: v}, unoCard{c: c, v: v})
		}
	}
	for i := 0; i < 4; i++ {
		d = append(d, unoCard{c: uw, v: "W"}, unoCard{c: uw, v: "W+4"})
	}
	return d
}

func buildUnoFlip() []unoCard {
	d := []unoCard{}
	pairs := [][2]unoColor{{ur, up}, {uy, ut}, {ug, uo}, {ub, uu}}
	for _, pc := range pairs {
		lc, dc := pc[0], pc[1]
		for n := 1; n <= 9; n++ {
			v := unoVal(strconv.Itoa(n))
			for i := 0; i < 2; i++ {
				d = append(d, unoCard{c: lc, v: v, sideB: &unoCard{c: dc, v: v}})
			}
		}
		for i := 0; i < 2; i++ {
			d = append(d, unoCard{c: lc, v: "D1", sideB: &unoCard{c: dc, v: "D5"}})
			d = append(d, unoCard{c: lc, v: "S", sideB: &unoCard{c: dc, v: "SE"}})
			d = append(d, unoCard{c: lc, v: "R", sideB: &unoCard{c: dc, v: "R"}})
			d = append(d, unoCard{c: lc, v: "F", sideB: &unoCard{c: dc, v: "F"}})
		}
		d = append(d, unoCard{c: uw, v: "W", sideB: &unoCard{c: uw, v: "W"}})
		d = append(d, unoCard{c: uw, v: "W+2", sideB: &unoCard{c: uw, v: "WDC"}})
	}
	return d
}

func (m *unoMatch) face(c unoCard) unoCard {
	if m.mode == "flip" && m.side == "dark" && c.sideB != nil {
		return *c.sideB
	}
	return c
}

func (UNOGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(UNOGame{}, len(playerIDs)); err != nil {
		return nil, err
	}
	m := &unoMatch{players: append([]string{}, playerIDs...), names: names, hands: map[string][]unoCard{}, dir: 1, mode: "classic", side: "light", setup: true}
	m.startRound()
	return m, nil
}

func (m *unoMatch) startRound() {
	var d []unoCard
	if m.mode == "flip" {
		d = buildUnoFlip()
	} else {
		d = buildUnoClassic()
	}
	rand.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	for _, p := range m.players {
		m.hands[p] = append([]unoCard{}, d[:7]...)
		d = d[7:]
	}
	i := 0
	for i < len(d) {
		f := m.face(d[i])
		if f.c != uw && f.v != "S" && f.v != "R" && f.v != "+2" && f.v != "D1" && f.v != "D5" && f.v != "SE" && f.v != "F" && f.v != "WDC" && f.v != "W+2" {
			break
		}
		i++
	}
	if i >= len(d) {
		i = 0
	}
	m.top = d[i]
	m.discard = []unoCard{d[i]}
	d = append(d[:i], d[i+1:]...)
	m.deck = d
	m.chosen = ""
	m.turn = 0
	m.dir = 1
	m.over = false
	m.winner = ""
	m.drawn = 0
	m.log = []string{"UNO " + m.mode + " started"}

	f := m.face(m.top)
	if f.v == "R" {
		if len(m.players) == 2 {
			m.turn = m.wrap(1)
		} else {
			m.dir = -1
			m.turn = m.wrap(-1)
		}
	}
}

func (m *unoMatch) wrap(i int) int {
	n := len(m.players)
	return ((i % n) + n) % n
}
func (m *unoMatch) next() int { return m.wrap(m.turn + m.dir) }

func (m *unoMatch) ensureDeck(n int) {
	if len(m.deck) >= n {
		return
	}
	if len(m.discard) <= 1 {
		return
	}
	top := m.discard[len(m.discard)-1]
	rest := append([]unoCard{}, m.discard[:len(m.discard)-1]...)
	rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	m.deck = append(m.deck, rest...)
	m.discard = []unoCard{top}
}

func (m *unoMatch) draw(pid string, n int) {
	m.ensureDeck(n)
	for i := 0; i < n && len(m.deck) > 0; i++ {
		c := m.deck[0]
		m.deck = m.deck[1:]
		m.hands[pid] = append(m.hands[pid], c)
	}
}

func (m *unoMatch) effColor() unoColor {
	if m.chosen != "" {
		return m.chosen
	}
	return m.face(m.top).c
}

func (m *unoMatch) hasColor(pid string, c unoColor) bool {
	for _, card := range m.hands[pid] {
		f := m.face(card)
		if f.c == c {
			return true
		}
	}
	return false
}

func (m *unoMatch) playable(c unoCard) bool {
	f := m.face(c)
	top := m.face(m.top)
	if f.c == uw {
		if f.v == "W+4" || f.v == "WDC" {
			return !m.hasColor(m.players[m.turn], m.effColor())
		}
		return true
	}
	if f.c == m.effColor() {
		return true
	}
	if f.v == top.v {
		return true
	}
	return false
}

func (m *unoMatch) ActivePlayer() string {
	if m.over {
		return ""
	}
	return m.players[m.turn]
}
func (m *unoMatch) IsOver() bool { return m.over }

func (m *unoMatch) applyEffect(pid string, card unoCard, chosen unoColor) {
	f := m.face(card)
	m.top = card
	m.discard = append(m.discard, card)
	m.chosen = chosen
	name := m.names[pid]
	if name == "" {
		name = pid
	}
	m.log = append([]string{fmt.Sprintf("%s: %s", name, m.face(card).label())}, m.log...)
	if len(m.hands[pid]) == 0 {
		m.over = true
		m.winner = pid
		return
	}

	if f.v == "F" {
		if m.side == "light" {
			m.side = "dark"
		} else {
			m.side = "light"
		}
		m.log = append([]string{"FLIP! side: " + m.side}, m.log...)
	}

	if f.v == "R" {
		if len(m.players) == 2 {
			m.turn = m.wrap(m.turn + 2*m.dir)
			return
		}
		m.dir = -m.dir
		m.turn = m.next()
		return
	}

	if f.v == "S" || f.v == "SE" {
		m.turn = m.wrap(m.turn + 2*m.dir)
		return
	}

	if f.v == "+2" || f.v == "D1" || f.v == "D5" {
		n := 2
		if f.v == "D1" {
			n = 1
		} else if f.v == "D5" {
			n = 5
		}
		np := m.next()
		m.draw(m.players[np], n)
		m.log = append([]string{fmt.Sprintf("%s +%d", m.players[np], n)}, m.log...)
		m.turn = m.wrap(m.turn + 2*m.dir)
		return
	}

	if f.v == "W+4" {
		np := m.next()
		m.draw(m.players[np], 4)
		m.turn = m.wrap(m.turn + 2*m.dir)
		return
	}
	if f.v == "WDC" {
		np := m.next()
		until := m.effColor()
		for {
			m.ensureDeck(1)
			if len(m.deck) == 0 {
				break
			}
			c := m.deck[0]
			m.deck = m.deck[1:]
			m.hands[m.players[np]] = append(m.hands[m.players[np]], c)
			if m.face(c).c == until {
				break
			}
		}
		m.turn = m.wrap(m.turn + 2*m.dir)
		return
	}
	if f.v == "W+2" {
		np := m.next()
		m.draw(m.players[np], 2)
		m.turn = m.wrap(m.turn + 2*m.dir)
		return
	}

	m.turn = m.next()
}

func (m *unoMatch) HandleMove(playerID, move string) error {
	if m.over {
		return fmt.Errorf("game is over")
	}
	if playerID != m.players[m.turn] {
		return fmt.Errorf("not your turn")
	}
	raw := strings.TrimSpace(move)
	parts := strings.Fields(strings.ToLower(raw))
	if len(parts) == 0 {
		return fmt.Errorf("empty move")
	}

	if m.setup && len(parts) == 2 && parts[0] == "mode" {
		switch parts[1] {
		case "classic", "flip":
			m.mode = parts[1]
			m.startRound()
			m.setup = true
			return nil
		default:
			return fmt.Errorf("mode: classic or flip")
		}
	}
	m.setup = false

	switch parts[0] {
	case "draw", "d", "take":
		if m.drawn != 0 {
			return fmt.Errorf("already drew")
		}
		m.draw(playerID, 1)
		m.drawn = len(m.hands[playerID])
		name := m.names[playerID]
		if name == "" {
			name = playerID
		}
		m.log = append([]string{name + " draws"}, m.log...)
		if len(m.log) > 8 {
			m.log = m.log[:8]
		}
		return nil
	case "pass":
		if m.drawn == 0 {
			return fmt.Errorf("draw first")
		}
		m.drawn = 0
		m.turn = m.next()
		return nil
	case "play", "p":
		if len(parts) < 2 {
			return fmt.Errorf("use: play <n> [color]")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > len(m.hands[playerID]) {
			return fmt.Errorf("bad card number")
		}
		card := m.hands[playerID][n-1]
		f := m.face(card)
		if m.drawn != 0 && n != m.drawn {
			return fmt.Errorf("after draw you may only play the drawn card or pass")
		}
		var chosen unoColor
		if f.c == uw {
			if len(parts) < 3 {
				return fmt.Errorf("choose color: play %d red/yellow/green/blue", n)
			}
			c, ok := unoParseColor(parts[2])
			if !ok {
				return fmt.Errorf("bad color")
			}
			if m.mode == "flip" && m.side == "dark" {
				if c == ur || c == uy || c == ug || c == ub {
					mp := map[unoColor]unoColor{ur: up, uy: ut, ug: uo, ub: uu}
					c = mp[c]
				}
			} else {
				if c == up || c == ut || c == uo || c == uu {
					mp := map[unoColor]unoColor{up: ur, ut: uy, uo: ug, uu: ub}
					c = mp[c]
				}
			}
			chosen = c
		}
		if !m.playable(card) {
			return fmt.Errorf("card doesn't match")
		}
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:n-1], hand[n:]...)
		m.drawn = 0
		m.applyEffect(playerID, card, chosen)
		if len(m.log) > 8 {
			m.log = m.log[:8]
		}
		return nil
	default:
		_, err := strconv.Atoi(parts[0])
		if err == nil {
			newMove := "play " + parts[0]
			if len(parts) > 1 {
				newMove += " " + parts[1]
			}
			return m.HandleMove(playerID, newMove)
		}
		_ = err
		return fmt.Errorf("commands: play <n> [color], draw, pass")
	}
}

func (m *unoMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	board := []string{}
	top := m.face(m.top)
	colorName := unoColorName(m.effColor(), lang)
	line := fmt.Sprintf("Mode: %s | Top: %s | Color: %s | Dir: %d", m.mode, top.label(), colorName, m.dir)
	if lang == i18n.RU {
		line = fmt.Sprintf("Режим: %s | Верх: %s | Цвет: %s | Направление: %d", m.mode, top.label(), colorName, m.dir)
	}
	if m.mode == "flip" {
		line += " | side: " + m.side
	}
	board = append(board, line, "")
	for _, p := range m.players {
		name := m.names[p]
		if name == "" {
			name = p
		}
		mark := "  "
		if p == m.ActivePlayer() {
			mark = "> "
		}
		if lang == i18n.RU {
			board = append(board, fmt.Sprintf("%s%s: %d карт", mark, name, len(m.hands[p])))
		} else {
			board = append(board, fmt.Sprintf("%s%s: %d cards", mark, name, len(m.hands[p])))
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
	type hc struct {
		i int
		s string
	}
	list := []hc{}
	for i, c := range hand {
		list = append(list, hc{i: i + 1, s: m.face(c).label()})
	}
	sort.SliceStable(list, func(i, j int) bool { return false })
	for _, h := range list {
		cells = append(cells, fmt.Sprintf("%d:%s", h.i, h.s))
	}
	board = append(board, strings.Join(cells, "  "))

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
		if m.drawn != 0 {
			if lang == i18n.RU {
				status = "Вы взяли карту. Сыграйте её ('play N') или 'pass'."
			} else {
				status = "You drew. Play it ('play N') or 'pass'."
			}
		} else {
			if lang == i18n.RU {
				status = "Ваш ход: play <n> [цвет] / draw (или mode flip до первого хода)"
			} else {
				status = "Your turn: play <n> [color] / draw (or 'mode flip' before first move)"
			}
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
