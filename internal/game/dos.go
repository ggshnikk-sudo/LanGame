package game

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type DOSGame struct{}

func (DOSGame) Info() Info {
	return Info{
		ID: "dos", NameEN: "DOS", NameRU: "DOS", MinPlayers: 2, MaxPlayers: 4,
		RulesEN: "DOS (2-4). Match cards from your hand to the Center Row by NUMBER.\n" +
			"On your turn: 'match <hand#> <center#> [as N]' (one card matches center number), 'dmatch <h1> <h2> <center#> [as N M]' (two cards sum to center number).\n" +
			"If no match: 'draw' (then match if possible, otherwise place a card to center: 'center <hand#> [as N]'). End turn with 'done'.\n" +
			"Color match bonus: place an extra card into center ('bonus <hand#> [as N]' or 'skip'). Double color match (dmatch, both match center color): others draw 1.\n" +
			"Wild # is any number 1-10 in its color (declare with 'as N'). Wild DOS is 2.\n" +
			"When you go down to 2 cards, say 'dos'. Forgetting gives +2 at end of turn. First to empty hand wins.",
		RulesRU: "DOS (2-4). Подбирайте карты из руки к картам в Центре по ЧИСЛУ.\n" +
			"Ход: 'match <рука#> <центр#> [as N]' (одна карта = число в центре), 'dmatch <р1> <р2> <центр#> [as N M]' (две карты в сумме = число).\n" +
			"Если нет совпадения: 'draw' (затем match, если получилось, иначе положите карту в центр: 'center <рука#> [as N]'). Завершите ход 'done'.\n" +
			"Бонус за совпадение цвета: положите доп. карту в центр ('bonus <рука#> [as N]' или 'skip'). Двойной цвет (dmatch, оба цвета совпали): остальные берут 1 карту.\n" +
			"Wild # — любое число 1-10 своего цвета (укажите 'as N'). Wild DOS = 2.\n" +
			"Когда осталось 2 карты, напишите 'dos'. Забыл — +2 в конце хода. Побеждает тот, кто первым опустошит руку.",
	}
}

type dosCard struct {
	color string // r,y,g,b,W
	val   string // 1-10, #, WDOS
}

func (c dosCard) label() string {
	if c.val == "WDOS" {
		return "W-DOS"
	}
	return strings.ToUpper(c.color) + c.val
}

func (c dosCard) isWildNum() bool { return c.val == "#" }
func (c dosCard) isWildDos() bool { return c.val == "WDOS" }

func (c dosCard) fixedNum() (int, bool) {
	if c.val == "#" || c.val == "WDOS" {
		return 0, false
	}
	n, err := strconv.Atoi(c.val)
	if err != nil {
		return 0, false
	}
	return n, true
}

func (c dosCard) colorKey() string {
	if c.color == "W" {
		return ""
	}
	return c.color
}

type dosCenter struct {
	card    dosCard
	num     int    // declared/resolved number
	color   string // effective color (for wild # this is card color; for WDOS "")
	matched bool
}

type dosMatch struct {
	players   []string
	names     map[string]string
	hands     map[string][]dosCard
	deck      []dosCard
	discard   []dosCard
	center    []dosCenter
	turn      int
	over      bool
	winner    string
	log       []string
	state     string // act, drawn, mustplace, bonus
	bonusLeft int
	dosSaid   bool
}

func buildDOSDeck() []dosCard {
	d := []dosCard{}
	colors := []string{"r", "y", "g", "b"}
	for _, c := range colors {
		for _, n := range []int{1, 3, 4, 5} {
			for i := 0; i < 3; i++ {
				d = append(d, dosCard{color: c, val: strconv.Itoa(n)})
			}
		}
		for n := 6; n <= 10; n++ {
			for i := 0; i < 2; i++ {
				d = append(d, dosCard{color: c, val: strconv.Itoa(n)})
			}
		}
		for i := 0; i < 2; i++ {
			d = append(d, dosCard{color: c, val: "#"})
		}
	}
	for i := 0; i < 12; i++ {
		d = append(d, dosCard{color: "W", val: "WDOS"})
	}
	return d
}

func (DOSGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(DOSGame{}, len(playerIDs)); err != nil {
		return nil, err
	}
	m := &dosMatch{players: append([]string{}, playerIDs...), names: names, hands: map[string][]dosCard{}, state: "act"}
	deck := buildDOSDeck()
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	for _, p := range m.players {
		m.hands[p] = append([]dosCard{}, deck[:7]...)
		deck = deck[7:]
	}
	// center: 2 numeric cards
	for len(m.center) < 2 && len(deck) > 0 {
		c := deck[0]
		deck = deck[1:]
		if c.isWildNum() || c.isWildDos() {
			deck = append(deck, c)
			continue
		}
		n, _ := c.fixedNum()
		m.center = append(m.center, dosCenter{card: c, num: n, color: c.color})
	}
	// fallback (shouldn't happen)
	for len(m.center) < 2 && len(deck) > 0 {
		c := deck[0]
		deck = deck[1:]
		n, ok := c.fixedNum()
		if !ok {
			n = 2
		}
		col := c.color
		if col == "W" {
			col = ""
		}
		m.center = append(m.center, dosCenter{card: c, num: n, color: col})
	}
	m.deck = deck
	m.log = append(m.log, "DOS started / DOS начался")
	return m, nil
}

func (m *dosMatch) ActivePlayer() string {
	if m.over {
		return ""
	}
	return m.players[m.turn]
}
func (m *dosMatch) IsOver() bool { return m.over }

func (m *dosMatch) ensureDeck(n int) {
	if len(m.deck) >= n {
		return
	}
	if len(m.discard) == 0 {
		return
	}
	rand.Shuffle(len(m.discard), func(i, j int) { m.discard[i], m.discard[j] = m.discard[j], m.discard[i] })
	m.deck = append(m.deck, m.discard...)
	m.discard = nil
}

func (m *dosMatch) drawTo(pid string, n int) {
	m.ensureDeck(n)
	for i := 0; i < n && len(m.deck) > 0; i++ {
		c := m.deck[0]
		m.deck = m.deck[1:]
		m.hands[pid] = append(m.hands[pid], c)
	}
}

func (m *dosMatch) name(pid string) string {
	n := m.names[pid]
	if n == "" {
		return pid
	}
	return n
}

func (m *dosMatch) addLog(s string) {
	m.log = append([]string{s}, m.log...)
	if len(m.log) > 10 {
		m.log = m.log[:10]
	}
}

func (m *dosMatch) endTurn() {
	if m.state != "bonus" && m.bonusLeft > 0 {
		m.state = "bonus"
		return
	}
	// discard matched center cards
	newCenter := []dosCenter{}
	for _, e := range m.center {
		if e.matched {
			m.discard = append(m.discard, e.card)
		} else {
			newCenter = append(newCenter, e)
		}
	}
	m.center = newCenter
	// refill center to 2
	for len(m.center) < 2 {
		m.ensureDeck(1)
		if len(m.deck) == 0 {
			break
		}
		c := m.deck[0]
		m.deck = m.deck[1:]
		n, ok := c.fixedNum()
		col := c.color
		if c.isWildNum() {
			n = 0 // unresolved; but center should be numeric; force 1 as fallback
			n = 1
			col = c.color
		} else if c.isWildDos() {
			n = 2
			col = ""
		} else if !ok {
			n = 1
		}
		m.center = append(m.center, dosCenter{card: c, num: n, color: col})
	}
	// DOS penalty
	pid := m.players[m.turn]
	if len(m.hands[pid]) == 2 && !m.dosSaid {
		m.drawTo(pid, 2)
		m.addLog(m.name(pid) + " forgot DOS! +2")
	}
	m.dosSaid = false
	m.bonusLeft = 0
	m.state = "act"
	m.turn = (m.turn + 1) % len(m.players)
}

func parseAsNums(args []string) []int {
	// collect ints that appear after 'as' or any ints in tail; caller decides
	nums := []int{}
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err == nil {
			nums = append(nums, n)
		}
	}
	return nums
}

func (m *dosMatch) handCardNum(c dosCard, declared *int) (int, error) {
	if c.isWildDos() {
		return 2, nil
	}
	if c.isWildNum() {
		if declared == nil {
			return 0, fmt.Errorf("wild # needs number: add 'as N'")
		}
		if *declared < 1 || *declared > 10 {
			return 0, fmt.Errorf("wild # number must be 1-10")
		}
		return *declared, nil
	}
	n, ok := c.fixedNum()
	if !ok {
		return 0, fmt.Errorf("bad card")
	}
	return n, nil
}

func (m *dosMatch) centerCardNum(e dosCenter, declared *int) (int, error) {
	if e.card.isWildDos() {
		return 2, nil
	}
	if e.card.isWildNum() {
		if declared != nil {
			if *declared < 1 || *declared > 10 {
				return 0, fmt.Errorf("center number must be 1-10")
			}
			return *declared, nil
		}
		if e.num > 0 {
			return e.num, nil
		}
		return 0, fmt.Errorf("center wild # needs number: add 'as N'")
	}
	return e.num, nil
}

func (m *dosMatch) cardColorForBonus(c dosCard, declaredColor string) string {
	if c.isWildDos() {
		return declaredColor
	}
	if c.isWildNum() {
		return c.color
	}
	return c.color
}

func (m *dosMatch) resolveColor(argColor string) string {
	argColor = strings.ToLower(strings.TrimSpace(argColor))
	switch argColor {
	case "r", "red":
		return "r"
	case "y", "yellow":
		return "y"
	case "g", "green":
		return "g"
	case "b", "blue":
		return "b"
	}
	return ""
}

func extractDeclared(args []string) (nums []int, color string) {
	for _, a := range args {
		la := strings.ToLower(a)
		if la == "as" {
			continue
		}
		if n, err := strconv.Atoi(la); err == nil {
			nums = append(nums, n)
			continue
		}
		switch la {
		case "r", "red", "y", "yellow", "g", "green", "b", "blue":
			color = string(la[0])
		}
	}
	return
}

func (m *dosMatch) HandleMove(playerID, move string) error {
	if m.over {
		return fmt.Errorf("game is over")
	}
	if playerID != m.players[m.turn] {
		return fmt.Errorf("not your turn")
	}
	raw := strings.TrimSpace(move)
	parts := strings.Fields(raw)
	if len(parts) == 0 {
		return fmt.Errorf("empty move")
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	switch cmd {
	case "dos":
		if len(m.hands[playerID]) == 2 {
			m.dosSaid = true
			m.addLog(m.name(playerID) + ": DOS!")
			return nil
		}
		return fmt.Errorf("DOS can be called only when you have 2 cards")

	case "done", "pass", "end":
		if m.state == "mustplace" {
			return fmt.Errorf("you must place a card to center: center <hand#> [as N]")
		}
		if m.state == "bonus" && m.bonusLeft > 0 {
			return fmt.Errorf("place bonus cards (%d left) or use 'skip'", m.bonusLeft)
		}
		m.endTurn()
		return nil

	case "skip":
		if m.state != "bonus" || m.bonusLeft <= 0 {
			return fmt.Errorf("nothing to skip")
		}
		m.bonusLeft = 0
		m.endTurn()
		return nil

	case "draw", "d", "take":
		if m.state != "act" {
			return fmt.Errorf("draw is only available at start of turn")
		}
		m.drawTo(playerID, 1)
		m.addLog(m.name(playerID) + " draws")
		m.state = "drawn"
		// if drawn card creates a possible match, player can match; else must place
		if m.hasAnyMatch(playerID) {
			// stay in drawn; allow match or also allow placing? simpler: allow match, or they can place via center
			// keep state drawn (match commands accept act/drawn)
			return nil
		}
		m.state = "mustplace"
		return nil

	case "center", "place":
		if m.state != "drawn" && m.state != "mustplace" {
			return fmt.Errorf("center placement is only after draw/no match")
		}
		if len(args) < 1 {
			return fmt.Errorf("use: center <hand#> [as N]")
		}
		hi, err := strconv.Atoi(args[0])
		if err != nil || hi < 1 || hi > len(m.hands[playerID]) {
			return fmt.Errorf("bad hand card number")
		}
		card := m.hands[playerID][hi-1]
		declNums, _ := extractDeclared(args[1:])
		var decl *int
		if len(declNums) > 0 {
			decl = &declNums[0]
		}
		num, err := m.handCardNum(card, decl)
		if err != nil {
			return err
		}
		col := card.color
		if card.isWildDos() {
			col = ""
		}
		// remove
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:hi-1], hand[hi:]...)
		m.center = append(m.center, dosCenter{card: card, num: num, color: col})
		m.addLog(m.name(playerID) + " places " + card.label() + " to center")
		m.endTurn()
		return nil

	case "bonus":
		if m.state != "bonus" || m.bonusLeft <= 0 {
			return fmt.Errorf("no bonus to place")
		}
		if len(args) < 1 {
			return fmt.Errorf("use: bonus <hand#> [as N]")
		}
		hi, err := strconv.Atoi(args[0])
		if err != nil || hi < 1 || hi > len(m.hands[playerID]) {
			return fmt.Errorf("bad hand card number")
		}
		card := m.hands[playerID][hi-1]
		declNums, _ := extractDeclared(args[1:])
		var decl *int
		if len(declNums) > 0 {
			decl = &declNums[0]
		}
		num, err := m.handCardNum(card, decl)
		if err != nil {
			return err
		}
		col := card.color
		if card.isWildDos() {
			col = ""
		}
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:hi-1], hand[hi:]...)
		m.center = append(m.center, dosCenter{card: card, num: num, color: col})
		m.bonusLeft--
		m.addLog(m.name(playerID) + " bonus -> " + card.label())
		if len(m.hands[playerID]) == 0 {
			m.over = true
			m.winner = playerID
			return nil
		}
		if m.bonusLeft == 0 {
			m.endTurn()
		}
		return nil

	case "match", "m":
		if m.state == "mustplace" {
			return fmt.Errorf("no match available; place a card: center <hand#> [as N]")
		}
		if m.state != "act" && m.state != "drawn" {
			return fmt.Errorf("cannot match now")
		}
		nums := parseAsNums(args)
		if len(nums) < 2 {
			return fmt.Errorf("use: match <hand#> <center#> [as N]")
		}
		hi, ci := nums[0], nums[1]
		if hi < 1 || hi > len(m.hands[playerID]) {
			return fmt.Errorf("bad hand card number")
		}
		if ci < 1 || ci > len(m.center) || m.center[ci-1].matched {
			return fmt.Errorf("bad center card")
		}
		declNums, declColor := extractDeclared(args[2:])
		var decl *int
		if len(declNums) > 0 {
			decl = &declNums[0]
		}
		card := m.hands[playerID][hi-1]
		center := m.center[ci-1]
		hn, err := m.handCardNum(card, decl)
		if err != nil {
			return err
		}
		cn, err := m.centerCardNum(center, decl)
		if err != nil {
			return err
		}
		if hn != cn {
			return fmt.Errorf("numbers do not match: %d vs %d", hn, cn)
		}
		// apply
		hand := m.hands[playerID]
		m.hands[playerID] = append(hand[:hi-1], hand[hi:]...)
		m.center[ci-1].matched = true
		m.addLog(fmt.Sprintf("%s matched %s -> center %d", m.name(playerID), card.label(), ci))
		// color bonus
		handColor := m.cardColorForBonus(card, declColor)
		centerColor := center.color
		if handColor != "" && centerColor != "" && handColor == centerColor {
			m.bonusLeft++
			m.addLog(m.name(playerID) + " color match bonus! (+1 bonus place)")
		}
		// played hand card goes to discard now; matched center card is discarded at endTurn
		m.pendingPlay(ci-1, card)
		if len(m.hands[playerID]) == 0 {
			m.over = true
			m.winner = playerID
			return nil
		}
		m.state = "act"
		return nil

	case "dmatch", "dm", "double":
		if m.state == "mustplace" {
			return fmt.Errorf("no match available; place a card: center <hand#> [as N]")
		}
		if m.state != "act" && m.state != "drawn" {
			return fmt.Errorf("cannot match now")
		}
		nums := parseAsNums(args)
		if len(nums) < 3 {
			return fmt.Errorf("use: dmatch <hand1#> <hand2#> <center#> [as N M]")
		}
		h1, h2, ci := nums[0], nums[1], nums[2]
		if h1 < 1 || h1 > len(m.hands[playerID]) || h2 < 1 || h2 > len(m.hands[playerID]) || h1 == h2 {
			return fmt.Errorf("bad hand card numbers")
		}
		if ci < 1 || ci > len(m.center) || m.center[ci-1].matched {
			return fmt.Errorf("bad center card")
		}
		declNums, declColor := extractDeclared(args[3:])
		// assign declared numbers to wild # cards in order h1,h2,center
		declIdx := 0
		nextDecl := func() *int {
			if declIdx < len(declNums) {
				v := declNums[declIdx]
				declIdx++
				return &v
			}
			return nil
		}
		c1 := m.hands[playerID][h1-1]
		c2 := m.hands[playerID][h2-1]
		center := m.center[ci-1]
		var d1, d2, dc *int
		if c1.isWildNum() {
			d1 = nextDecl()
		}
		if c2.isWildNum() {
			d2 = nextDecl()
		}
		if center.card.isWildNum() {
			dc = nextDecl()
		}
		n1, err := m.handCardNum(c1, d1)
		if err != nil {
			return err
		}
		n2, err := m.handCardNum(c2, d2)
		if err != nil {
			return err
		}
		cn, err := m.centerCardNum(center, dc)
		if err != nil {
			return err
		}
		if n1+n2 != cn {
			return fmt.Errorf("sum %d+%d != %d", n1, n2, cn)
		}
		// remove two cards (higher index first)
		hi, lo := h1-1, h2-1
		if hi < lo {
			hi, lo = lo, hi
		}
		hand := m.hands[playerID]
		hand = append(hand[:hi], hand[hi+1:]...)
		hand = append(hand[:lo], hand[lo+1:]...)
		m.hands[playerID] = hand
		m.center[ci-1].matched = true
		m.pendingPlay(ci-1, c1)
		m.pendingPlay(ci-1, c2)
		m.addLog(fmt.Sprintf("%s dmatch %s+%s -> center %d", m.name(playerID), c1.label(), c2.label(), ci))
		// double color match bonus
		col1 := m.cardColorForBonus(c1, declColor)
		col2 := m.cardColorForBonus(c2, declColor)
		cc := center.color
		if col1 != "" && col2 != "" && cc != "" && col1 == cc && col2 == cc {
			m.bonusLeft++
			for _, p := range m.players {
				if p != playerID {
					m.drawTo(p, 1)
				}
			}
			m.addLog("DOUBLE COLOR MATCH! others +1 card, bonus place")
		}
		if len(m.hands[playerID]) == 0 {
			m.over = true
			m.winner = playerID
			return nil
		}
		m.state = "act"
		return nil

	default:
		// allow shorthand: "1 2" as match? no, be explicit
		return fmt.Errorf("commands: match/dmatch/draw/center/done/bonus/skip/dos")
	}
}

func (m *dosMatch) pendingPlay(centerIdx int, card dosCard) {
	// store played hand cards as discard; mark by appending. Center card is discarded at endTurn.
	m.discard = append(m.discard, card)
	_ = centerIdx
}

func (m *dosMatch) hasAnyMatch(playerID string) bool {
	hand := m.hands[playerID]
	for _, e := range m.center {
		if e.matched {
			continue
		}
		cn := e.num
		// single
		for _, c := range hand {
			hn, ok := m.cardNumSimple(c)
			if ok && hn == cn {
				return true
			}
			if c.isWildNum() || c.isWildDos() {
				return true // can declare
			}
		}
		// double
		for i := 0; i < len(hand); i++ {
			for j := i + 1; j < len(hand); j++ {
				ni, oki := m.cardNumSimple(hand[i])
				nj, okj := m.cardNumSimple(hand[j])
				if oki && okj && ni+nj == cn {
					return true
				}
				if (!oki || !okj) && (hand[i].isWildNum() || hand[i].isWildDos() || hand[j].isWildNum() || hand[j].isWildDos()) {
					// possible with declaration
					return true
				}
			}
		}
	}
	return false
}

func (m *dosMatch) cardNumSimple(c dosCard) (int, bool) {
	if c.isWildDos() {
		return 2, true
	}
	if c.isWildNum() {
		return 0, false
	}
	return c.fixedNum()
}

func (m *dosMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	board := []string{}
	if lang == i18n.RU {
		board = append(board, fmt.Sprintf("DOS | Колода: %d | Сброс: %d", len(m.deck), len(m.discard)))
	} else {
		board = append(board, fmt.Sprintf("DOS | Deck: %d | Discard: %d", len(m.deck), len(m.discard)))
	}
	// center
	centerParts := []string{}
	for i, e := range m.center {
		mark := ""
		if e.matched {
			mark = "[x]"
		}
		centerParts = append(centerParts, fmt.Sprintf("%d)%s%s", i+1, e.card.label(), mark))
	}
	if lang == i18n.RU {
		board = append(board, "Центр: "+strings.Join(centerParts, "  "))
	} else {
		board = append(board, "Center: "+strings.Join(centerParts, "  "))
	}
	board = append(board, "")
	for _, p := range m.players {
		name := m.name(p)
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
	for i, c := range hand {
		cells = append(cells, fmt.Sprintf("%d:%s", i+1, c.label()))
	}
	board = append(board, strings.Join(cells, "  "))

	status := ""
	if m.over {
		w := m.name(m.winner)
		if lang == i18n.RU {
			status = "Игра окончена. Победитель: " + w
		} else {
			status = "Game over. Winner: " + w
		}
	} else if m.ActivePlayer() == playerID {
		if lang == i18n.RU {
			switch m.state {
			case "bonus":
				status = fmt.Sprintf("Бонус: положите карту в центр ('bonus <n> [as N]') или 'skip'. Осталось: %d", m.bonusLeft)
			case "mustplace":
				status = "Совпадений нет. Положите карту в центр: 'center <n> [as N]'"
			case "drawn":
				status = "Карта взята. Можно 'match/dmatch ...' или 'center <n> [as N]'."
			default:
				status = "Ваш ход: match / dmatch / draw / done / dos"
			}
		} else {
			switch m.state {
			case "bonus":
				status = fmt.Sprintf("Bonus: place a card to center ('bonus <n> [as N]') or 'skip'. Left: %d", m.bonusLeft)
			case "mustplace":
				status = "No match. Place a card to center: 'center <n> [as N]'"
			case "drawn":
				status = "Drew a card. You may 'match/dmatch ...' or 'center <n> [as N]'."
			default:
				status = "Your turn: match / dmatch / draw / done / dos"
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
