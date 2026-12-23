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

type SeaBattleGame struct{}

func (SeaBattleGame) Info() Info {
	return Info{
		ID: "seabattle", NameEN: "Sea Battle 6x6", NameRU: "Морской бой 6x6",
		MinPlayers: 2, MaxPlayers: 2,
		RulesEN: "6x6 sea battle. Fleet: one 3-cell ship, two 2-cell ships, five 1-cell ships (11 cells). Ships do not touch, even diagonally. Fleets are placed automatically.\nCommands: A1 or 1 1 (column row), also 'fire B3'. Hit gives another turn, miss passes turn.\nSink all enemy cells to win.",
		RulesRU: "Морской бой на поле 6x6. Флот: один 3-клеточный, два 2-клеточных, пять 1-клеточных кораблей (11 клеток). Корабли не касаются даже по диагонали. Расстановка автоматическая.\nХод: A1 или 1 1 (столбец строка), также 'fire B3'. Попадание даёт ещё ход, промах передаёт ход.\nПотопите все клетки противника, чтобы победить.",
	}
}

type sbShip struct{ cells [][2]int; hits int }
type sbBoard struct {
	own   [6][6]int // 0 empty, >0 ship id
	shot  [6][6]bool
	ships map[int]*sbShip
	hit   int
}

type seaBattleMatch struct {
	players [2]string
	names   map[string]string
	boards  map[string]*sbBoard
	turn    int
	over    bool
	winner  string
	log     []string
}

func (SeaBattleGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(SeaBattleGame{}, len(playerIDs)); err != nil { return nil, err }
	m := &seaBattleMatch{names: names, boards: map[string]*sbBoard{}, turn: 0}
	copy(m.players[:], playerIDs)
	for _, id := range playerIDs { m.boards[id] = newSBBoard() }
	m.log = append(m.log, "Fleet placed / Флот расставлен")
	return m, nil
}

func newSBBoard() *sbBoard {
	fleet := []int{3, 2, 2, 1, 1, 1, 1, 1}
	b := &sbBoard{ships: map[int]*sbShip{}}
	for attempt := 0; attempt < 200; attempt++ {
		var own [6][6]int
		okAll := true
		for si, ln := range fleet {
			placed := false
			for t := 0; t < 400; t++ {
				horiz := rand.Intn(2) == 0
				x0 := rand.Intn(6 - ternInt(horiz, ln-1, 0))
				y0 := rand.Intn(6 - ternInt(horiz, 0, ln-1))
				free := true
				for k := 0; k < ln; k++ {
					x := x0 + ternInt(horiz, k, 0)
					y := y0 + ternInt(horiz, 0, k)
					for dy := -1; dy <= 1; dy++ { for dx := -1; dx <= 1; dx++ {
						nx, ny := x+dx, y+dy
						if nx>=0 && nx<6 && ny>=0 && ny<6 && own[ny][nx]!=0 { free = false }
					}}
				}
				if !free { continue }
				b.ships[si+1] = &sbShip{}
				for k := 0; k < ln; k++ {
					x := x0 + ternInt(horiz, k, 0); y := y0 + ternInt(horiz, 0, k)
					own[y][x] = si+1
					b.ships[si+1].cells = append(b.ships[si+1].cells, [2]int{x,y})
				}
				placed = true; break
			}
			if !placed { okAll = false; break }
		}
		if okAll { b.own = own; return b }
	}
	return b
}
func ternInt(c bool, a, b int) int { if c { return a }; return b }

func (m *seaBattleMatch) ActivePlayer() string { if m.over { return "" }; return m.players[m.turn] }
func (m *seaBattleMatch) IsOver() bool { return m.over }

func parseSBCoord(move string) (int, int, error) {
	s := strings.ToUpper(strings.TrimSpace(move))
	s = strings.TrimPrefix(s, "FIRE ")
	s = strings.ReplaceAll(s, ",", " ")
	parts := strings.Fields(s)
	if len(parts) == 1 && len(parts[0]) >= 2 {
		p := parts[0]
		// A1 or 1A
		if p[0] >= 'A' && p[0] <= 'F' {
			x := int(p[0]-'A'); y, err := strconv.Atoi(p[1:]); if err==nil { return x, y-1, nil }
		}
		if p[len(p)-1] >= 'A' && p[len(p)-1] <= 'F' {
			x := int(p[len(p)-1]-'A'); y, err := strconv.Atoi(p[:len(p)-1]); if err==nil { return x, y-1, nil }
		}
	}
	if len(parts) == 2 {
		// try col row (numbers)
		a, err1 := strconv.Atoi(parts[0]); b, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil { return a-1, b-1, nil } // x y as 1-based
	}
	return 0,0, fmt.Errorf("use A1 or 1 2")
}

func (m *seaBattleMatch) HandleMove(playerID, move string) error {
	if m.over { return fmt.Errorf("game is over") }
	if playerID != m.players[m.turn] { return fmt.Errorf("not your turn") }
	x,y,err := parseSBCoord(move); if err!=nil { return err }
	if x<0||x>=6||y<0||y>=6 { return fmt.Errorf("out of range") }
	enemy := m.players[1-m.turn]
	g := m.boards[enemy]
	if g.shot[y][x] { return fmt.Errorf("already shot") }
	g.shot[y][x] = true
	si := g.own[y][x]
	who := m.names[playerID]; if who=="" { who = playerID }
	coord := fmt.Sprintf("%c%d", 'A'+x, y+1)
	if si > 0 {
		g.hit++; g.ships[si].hits++
		if g.ships[si].hits == len(g.ships[si].cells) {
			m.log = append([]string{fmt.Sprintf("%s: %s - sunk!", who, coord)}, m.log...)
		} else {
			m.log = append([]string{fmt.Sprintf("%s: %s - hit", who, coord)}, m.log...)
		}
		if g.hit >= 11 { m.over = true; m.winner = playerID; m.log = append([]string{who+" won!"}, m.log...) }
		// keep turn on hit
	} else {
		m.log = append([]string{fmt.Sprintf("%s: %s - miss", who, coord)}, m.log...)
		m.turn = 1-m.turn
	}
	if len(m.log) > 8 { m.log = m.log[:8] }
	return nil
}

func (m *seaBattleMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	enemyID := m.players[0]; if enemyID == playerID { enemyID = m.players[1] }
	my := m.boards[playerID]; en := m.boards[enemyID]
	cell := func(g *sbBoard, x,y int, showShips bool) string {
		if g.shot[y][x] {
			if g.own[y][x] > 0 {
				// sunk?
				s := g.ships[g.own[y][x]]
				if s!=nil && s.hits == len(s.cells) { return "X" }
				return "*"
			}
			return "·"
		}
		if showShips && g.own[y][x] > 0 { return "█" }
		return "~"
	}
	board := []string{"    A B C D E F    A B C D E F"}
	for y := 0; y < 6; y++ {
		left := []string{}; right := []string{}
		for x := 0; x < 6; x++ { left = append(left, cell(my,x,y,true)); right = append(right, cell(en,x,y,false)) }
		board = append(board, fmt.Sprintf("  %d %s  %d %s", y+1, strings.Join(left," "), y+1, strings.Join(right," ")))
	}
	you := "Your sea"; foe := "Enemy"
	if lang == i18n.RU { you = "Ваше море"; foe = "Враг" }
	board = append([]string{fmt.Sprintf("  %s           %s", you, foe)}, board...)
	status := ""
	if m.over {
		w := m.names[m.winner]; if w=="" { w=m.winner }
		if lang==i18n.RU { status = "Игра окончена. Победитель: "+w } else { status = "Game over. Winner: "+w }
	} else if m.ActivePlayer()==playerID {
		if lang==i18n.RU { status = "Ваш ход. Введите клетку (например B3)." } else { status = "Your turn. Enter a cell (e.g. B3)." }
	} else {
		n := m.names[m.ActivePlayer()]; if n=="" { n=m.ActivePlayer() }
		if lang==i18n.RU { status = "Ход соперника: "+n } else { status = "Opponent's turn: "+n }
	}
	prompt := "move> "; if lang==i18n.RU { prompt = "ход> " }
	logs := append([]string{}, m.log...)
	sort.SliceStable(logs, func(i,j int) bool { return false })
	_ = sort.SliceStable
	return protocol.GameState{Board: board, StatusLine: status, Prompt: prompt, YourTurn: m.ActivePlayer()==playerID, GameOver: m.over, Winner: m.winner, Log: logs, ActiveID: m.ActivePlayer()}
}
