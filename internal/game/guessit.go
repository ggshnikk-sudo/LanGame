package game

import (
	"fmt"
	"math/rand"
	"strings"
	"unicode"
	"unicode/utf8"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type GuessItGame struct{}

func (GuessItGame) Info() Info {
	return Info{ID: "guessit", NameEN: "Guess It", NameRU: "Угадай слово (Крокодил)", MinPlayers: 2, MaxPlayers: 2,
		RulesEN: "2 players: one describes a secret word, the other guesses. Describer sees the word and forbidden words.\nDescriber: type a clue (forbidden words are masked with ***). 'skip' to change word (max 2).\nGuesser: type your guess. A correct guess gives +1 point. Describer gets +1 if no skip was used in that round. Roles swap each round. First to 5 wins.",
		RulesRU: "2 игрока: один объясняет секретное слово, другой угадывает. Объясняющий видит слово и запретные слова.\nОбъясняющий: просто напишите подсказку (запретные слова маскируются ***). 'skip' или 'пропуск' — сменить слово (макс. 2).\nУгадывающий: просто напишите ответ. Верный ответ даёт +1 очко. Объясняющий получает +1, если не пропускал слово в этом раунде. Роли меняются каждый раунд. Первый до 5 — победил."}
}

type guessWord struct {
	word      string
	forbidden []string
	cat       string
}

var guessBankEN = []guessWord{
	{word: "apple", forbidden: []string{"fruit", "red", "tree", "pie"}, cat: "food"},
	{word: "football", forbidden: []string{"ball", "goal", "field", "team"}, cat: "sport"},
	{word: "airplane", forbidden: []string{"fly", "sky", "pilot", "airport"}, cat: "travel"},
	{word: "guitar", forbidden: []string{"music", "strings", "play", "instrument"}, cat: "music"},
	{word: "doctor", forbidden: []string{"hospital", "medicine", "sick", "patient"}, cat: "job"},
	{word: "pizza", forbidden: []string{"cheese", "italy", "slice", "oven"}, cat: "food"},
	{word: "book", forbidden: []string{"read", "pages", "library", "story"}, cat: "object"},
	{word: "moon", forbidden: []string{"night", "sky", "space", "sun"}, cat: "space"},
	{word: "computer", forbidden: []string{"keyboard", "screen", "internet", "mouse"}, cat: "tech"},
	{word: "cat", forbidden: []string{"pet", "meow", "animal", "dog"}, cat: "animal"},
	{word: "coffee", forbidden: []string{"drink", "morning", "cup", "caffeine"}, cat: "food"},
	{word: "movie", forbidden: []string{"cinema", "actor", "watch", "film"}, cat: "entertainment"},
	{word: "beach", forbidden: []string{"sand", "sea", "summer", "swim"}, cat: "place"},
	{word: "teacher", forbidden: []string{"school", "student", "class", "learn"}, cat: "job"},
	{word: "rain", forbidden: []string{"water", "weather", "umbrella", "cloud"}, cat: "nature"},
	{word: "phone", forbidden: []string{"call", "mobile", "screen", "message"}, cat: "tech"},
	{word: "cake", forbidden: []string{"sweet", "birthday", "bake", "sugar"}, cat: "food"},
	{word: "car", forbidden: []string{"drive", "road", "wheel", "engine"}, cat: "transport"},
	{word: "dog", forbidden: []string{"pet", "bark", "animal", "puppy"}, cat: "animal"},
	{word: "mountain", forbidden: []string{"climb", "high", "snow", "peak"}, cat: "nature"},
}

var guessBankRU = []guessWord{
	{word: "яблоко", forbidden: []string{"фрукт", "красное", "дерево", "сад"}, cat: "еда"},
	{word: "футбол", forbidden: []string{"мяч", "гол", "поле", "команда"}, cat: "спорт"},
	{word: "самолёт", forbidden: []string{"летать", "небо", "пилот", "аэропорт"}, cat: "транспорт"},
	{word: "гитара", forbidden: []string{"музыка", "струны", "играть", "инструмент"}, cat: "музыка"},
	{word: "врач", forbidden: []string{"больница", "лекарство", "болезнь", "пациент"}, cat: "профессия"},
	{word: "пицца", forbidden: []string{"сыр", "италия", "кусок", "печь"}, cat: "еда"},
	{word: "книга", forbidden: []string{"читать", "страницы", "библиотека", "история"}, cat: "предмет"},
	{word: "луна", forbidden: []string{"ночь", "небо", "космос", "солнце"}, cat: "космос"},
	{word: "компьютер", forbidden: []string{"клавиатура", "экран", "интернет", "мышь"}, cat: "техника"},
	{word: "кошка", forbidden: []string{"питомец", "мяу", "животное", "собака"}, cat: "животное"},
	{word: "кофе", forbidden: []string{"напиток", "утро", "чашка", "кофеин"}, cat: "еда"},
	{word: "фильм", forbidden: []string{"кино", "актёр", "смотреть", "сериал"}, cat: "развлечения"},
	{word: "пляж", forbidden: []string{"песок", "море", "лето", "купаться"}, cat: "место"},
	{word: "учитель", forbidden: []string{"школа", "ученик", "урок", "учить"}, cat: "профессия"},
	{word: "дождь", forbidden: []string{"вода", "погода", "зонт", "туча"}, cat: "природа"},
	{word: "телефон", forbidden: []string{"звонок", "мобильный", "экран", "сообщение"}, cat: "техника"},
	{word: "торт", forbidden: []string{"сладкий", "день рождения", "печь", "сахар"}, cat: "еда"},
	{word: "машина", forbidden: []string{"ехать", "дорога", "колесо", "двигатель"}, cat: "транспорт"},
	{word: "собака", forbidden: []string{"питомец", "лаять", "животное", "щенок"}, cat: "животное"},
	{word: "гора", forbidden: []string{"высоко", "снег", "вершина", "подниматься"}, cat: "природа"},
	{word: "крокодил", forbidden: []string{"река", "зубы", "зелёный", "ящер"}, cat: "животное"},
	{word: "баскетбол", forbidden: []string{"мяч", "кольцо", "корзина", "спорт"}, cat: "спорт"},
	{word: "гитарист", forbidden: []string{"гитара", "концерт", "музыка", "сцена"}, cat: "профессия"},
	{word: "холодильник", forbidden: []string{"еда", "мороз", "кухня", "дверца"}, cat: "техника"},
	{word: "корона", forbidden: []string{"царь", "голова", "золото", "монарх"}, cat: "предмет"},
	{word: "парашют", forbidden: []string{"прыгать", "небо", "самолёт", "купол"}, cat: "транспорт"},
	{word: "шоколад", forbidden: []string{"какао", "сладкий", "плитка", "конфета"}, cat: "еда"},
	{word: "библиотека", forbidden: []string{"книга", "читать", "полки", "тишина"}, cat: "место"},
	{word: "пожарный", forbidden: []string{"огонь", "машина", "шлем", "тушить"}, cat: "профессия"},
	{word: "зеркало", forbidden: []string{"отражение", "стекло", "смотреть", "ванная"}, cat: "предмет"},
	{word: "снеговик", forbidden: []string{"зима", "снег", "морковка", "шапка"}, cat: "природа"},
	{word: "театр", forbidden: []string{"сцена", "актёр", "спектакль", "билет"}, cat: "место"},
	{word: "велосипед", forbidden: []string{"колесо", "педали", "кататься", "руль"}, cat: "транспорт"},
	{word: "сова", forbidden: []string{"птица", "ночь", "глаза", "лес"}, cat: "животное"},
	{word: "арбуз", forbidden: []string{"полосатый", "лето", "сладкий", "косточки"}, cat: "еда"},
	{word: "зонт", forbidden: []string{"дождь", "погода", "ручка", "капли"}, cat: "предмет"},
	{word: "космонавт", forbidden: []string{"ракета", "космос", "шлем", "планета"}, cat: "профессия"},
	{word: "шахматы", forbidden: []string{"доска", "фигуры", "ход", "король"}, cat: "игры"},
	{word: "аквариум", forbidden: []string{"рыба", "вода", "стекло", "дома"}, cat: "предмет"},
	{word: "праздник", forbidden: []string{"подарки", "веселье", "даты", "гости"}, cat: "событие"},
}

type guessItMatch struct {
	players    [2]string
	names      map[string]string
	lang       i18n.Lang
	describer  int
	round      int
	word       guessWord
	score      map[string]int
	skips      int
	roundSkips int
	clues      []string
	over       bool
	winner     string
	log        []string
	used       map[int]bool
}

func (GuessItGame) NewMatch(playerIDs []string, names map[string]string) (Match, error) {
	if err := ValidatePlayerCount(GuessItGame{}, len(playerIDs)); err != nil {
		return nil, err
	}
	m := &guessItMatch{names: names, lang: i18n.EN, score: map[string]int{}, used: map[int]bool{}}
	copy(m.players[:], playerIDs)
	for _, p := range m.players {
		m.score[p] = 0
	}
	m.round = 1
	m.pickWord()
	return m, nil
}

func (m *guessItMatch) SetLang(lang i18n.Lang) {
	if m.lang == lang && m.word.word != "" {
		return
	}
	m.lang = lang
	m.used = map[int]bool{}
	if !m.over {
		m.clues = nil
		m.roundSkips = 0
		m.pickWord()
	}
}

func (m *guessItMatch) tr(ru, en string) string {
	if m.lang == i18n.RU {
		return ru
	}
	return en
}

func (m *guessItMatch) bank() []guessWord {
	if m.lang == i18n.RU {
		return guessBankRU
	}
	return guessBankEN
}

func (m *guessItMatch) pickWord() {
	b := m.bank()
	if len(m.used) >= len(b) {
		m.used = map[int]bool{}
	}
	idx := rand.Intn(len(b))
	for tries := 0; tries < 50 && m.used[idx]; tries++ {
		idx = rand.Intn(len(b))
	}
	m.used[idx] = true
	m.word = b[idx]
	m.clues = nil
	m.roundSkips = 0
	m.addLog(m.tr(
		fmt.Sprintf("Раунд %d: объясняет %s", m.round, m.name(m.players[m.describer])),
		fmt.Sprintf("Round %d: %s describes", m.round, m.name(m.players[m.describer]))))
}

func (m *guessItMatch) name(pid string) string {
	n := m.names[pid]
	if n == "" {
		return pid
	}
	return n
}
func (m *guessItMatch) addLog(s string) {
	m.log = append([]string{s}, m.log...)
	if len(m.log) > 10 {
		m.log = m.log[:10]
	}
}
func (m *guessItMatch) describerID() string { return m.players[m.describer] }
func (m *guessItMatch) guesserID() string   { return m.players[1-m.describer] }
func (m *guessItMatch) ActivePlayer() string {
	if m.over {
		return ""
	}
	return m.guesserID()
}
func (m *guessItMatch) IsOver() bool { return m.over }

func foldRune(r rune) rune {
	r = unicode.ToLower(r)
	if r == 'ё' {
		return 'е'
	}
	return r
}

func normalizeGuess(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(foldRune(r))
		} else if unicode.IsSpace(r) {
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func maskForbidden(text string, forbidden []string) string {
	runes := []rune(text)
	folded := make([]rune, len(runes))
	for i, r := range runes {
		folded[i] = foldRune(r)
	}
	masked := make([]bool, len(runes))
	for _, f := range forbidden {
		fr := []rune(normalizeGuess(f))
		if len(fr) == 0 {
			continue
		}
		for i := 0; i+len(fr) <= len(folded); i++ {
			ok := true
			for j := range fr {
				if folded[i+j] != fr[j] {
					ok = false
					break
				}
			}
			if ok {
				for j := i; j < i+len(fr); j++ {
					masked[j] = true
				}
				i += len(fr) - 1
			}
		}
	}
	var b strings.Builder
	inMask := false
	for i, r := range runes {
		if masked[i] {
			if !inMask {
				b.WriteString("***")
				inMask = true
			}
		} else {
			b.WriteRune(r)
			inMask = false
		}
	}
	return b.String()
}

func (m *guessItMatch) HandleMove(playerID, move string) error {
	if m.over {
		return fmt.Errorf("game is over")
	}
	raw := strings.TrimSpace(move)
	if raw == "" {
		return fmt.Errorf("empty move")
	}
	low := strings.ToLower(raw)
	parts := strings.Fields(low)
	cmd := parts[0]

	if playerID == m.describerID() {
		if cmd == "skip" || cmd == "пропуск" || cmd == "следующее" {
			if m.skips >= 2 {
				return fmt.Errorf("no skips left")
			}
			m.skips++
			m.roundSkips++
			m.addLog(m.tr(
				m.name(playerID)+" пропустил слово",
				m.name(playerID)+" skipped the word"))
			m.pickWord()
			return nil
		}
		text := raw
		if cmd == "say" || cmd == "clue" || cmd == "подсказка" {
			text = strings.TrimSpace(raw[len(parts[0]):])
		}
		if strings.TrimSpace(text) == "" {
			return fmt.Errorf("type a clue")
		}
		forbidden := append([]string{}, m.word.forbidden...)
		forbidden = append(forbidden, m.word.word)
		masked := maskForbidden(text, forbidden)
		m.clues = append(m.clues, masked)
		m.addLog(m.name(playerID) + ": " + masked)
		return nil
	}

	if playerID == m.guesserID() {
		guess := raw
		if cmd == "guess" || cmd == "g" || cmd == "ответ" {
			guess = strings.TrimSpace(raw[len(parts[0]):])
		}
		if strings.TrimSpace(guess) == "" {
			return fmt.Errorf("type your guess")
		}
		normGuess := normalizeGuess(guess)
		normWord := normalizeGuess(m.word.word)
		if normGuess == normWord || strings.Contains(normGuess, normWord) {
			m.score[m.guesserID()]++
			if m.roundSkips == 0 {
				m.score[m.describerID()]++
			}
			m.addLog(m.tr(
				m.name(playerID)+" угадал: "+m.word.word,
				m.name(playerID)+" guessed: "+m.word.word))
			if m.score[m.guesserID()] >= 5 {
				m.over = true
				m.winner = m.guesserID()
				return nil
			}
			m.describer = 1 - m.describer
			m.round++
			m.pickWord()
			return nil
		}
		m.addLog(m.tr(
			m.name(playerID)+": "+guess+" (неверно)",
			m.name(playerID)+": "+guess+" (wrong)"))
		return nil
	}

	return fmt.Errorf("not in this game")
}

func (m *guessItMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	board := []string{}
	if lang == i18n.RU {
		board = append(board, fmt.Sprintf("Раунд %d | Пропуски: %d/2", m.round, m.skips))
	} else {
		board = append(board, fmt.Sprintf("Round %d | Skips: %d/2", m.round, m.skips))
	}
	for _, p := range m.players {
		name := m.name(p)
		role := "угадывает"
		if p == m.describerID() {
			role = "объясняет"
		}
		if lang != i18n.RU {
			if role == "объясняет" {
				role = "describer"
			} else {
				role = "guesser"
			}
		}
		board = append(board, fmt.Sprintf("  %s (%s): %d", name, role, m.score[p]))
	}
	board = append(board, "")
	if playerID == m.describerID() {
		if lang == i18n.RU {
			board = append(board, "Слово: "+m.word.word+" ("+m.word.cat+")")
			board = append(board, "Нельзя говорить: "+strings.Join(m.word.forbidden, ", "))
		} else {
			board = append(board, "Word: "+m.word.word+" ("+m.word.cat+")")
			board = append(board, "Forbidden: "+strings.Join(m.word.forbidden, ", "))
		}
	} else {
		n := utf8.RuneCountInString(m.word.word)
		if lang == i18n.RU {
			board = append(board, "Слово: "+strings.Repeat("*", n)+" ("+fmt.Sprintf("%d букв", n)+")")
		} else {
			board = append(board, "Word: "+strings.Repeat("*", n)+" ("+fmt.Sprintf("%d letters", n)+")")
		}
	}
	board = append(board, "")
	if len(m.clues) > 0 {
		if lang == i18n.RU {
			board = append(board, "Подсказки:")
		} else {
			board = append(board, "Clues:")
		}
		for _, c := range m.clues {
			board = append(board, "- "+c)
		}
	}

	status := ""
	if m.over {
		w := m.name(m.winner)
		if lang == i18n.RU {
			status = "Игра окончена. Победитель: " + w
		} else {
			status = "Game over. Winner: " + w
		}
	} else if playerID == m.describerID() {
		if lang == i18n.RU {
			status = "Вы объясняете: напишите подсказку (или 'пропуск')."
		} else {
			status = "You describe. Type a clue (or 'skip')."
		}
	} else {
		if lang == i18n.RU {
			status = "Вы угадываете: напишите слово."
		} else {
			status = "You guess. Type your answer."
		}
	}
	prompt := "move> "
	if lang == i18n.RU {
		prompt = "ход> "
	}
	return protocol.GameState{Board: board, StatusLine: status, Prompt: prompt, YourTurn: !m.over, GameOver: m.over, Winner: m.winner, Log: append([]string{}, m.log...), ActiveID: m.guesserID()}
}
