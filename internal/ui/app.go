package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"langame/internal/game"
	"langame/internal/i18n"
	"langame/internal/netx"
	"langame/internal/protocol"
)

type screen int

const (
	screenMenu screen = iota
	screenSettings
	screenRules
	screenRulesDetail
	screenHostSetup
	screenJoinSetup
	screenLobbyHost
	screenLobbyJoin
	screenInGame
)

type netMsg protocol.Envelope
type netClosed struct{}
type errMsg struct{ err error }
type blinkMsg struct{}

type Model struct {
	lang     i18n.Lang
	name     string
	port     string
	address  string
	screen   screen
	cursor   int
	menu     []i18n.Key
	reg      *game.Registry
	games    []game.Game
	remoteGames []protocol.GameInfo
	selectedGame int
	rulesGame int

	server *netx.Server
	client *netx.Client

	playerID string
	lobby    protocol.LobbyState
	state    protocol.GameState
	status   string
	input    string

	msX int
	msY int
	blinkOn bool

	width  int
	height int
}

func New(reg *game.Registry) Model {
	games := reg.List()
	return Model{
		lang:   i18n.EN,
		name:   "Player",
		port:   "7777",
		address: "127.0.0.1:7777",
		screen: screenMenu,
		menu:   []i18n.Key{i18n.MenuHost, i18n.MenuJoin, i18n.MenuRules, i18n.MenuSettings, i18n.MenuQuit},
		reg:    reg,
		games:  games,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func listenNet(ch <-chan protocol.Envelope, done <-chan struct{}) tea.Cmd {
	return func() tea.Msg {
		select {
		case env, ok := <-ch:
			if !ok {
				return netClosed{}
			}
			return netMsg(env)
		case <-done:
			return netClosed{}
		}
	}
}

func blinkCmd() tea.Cmd {
	return tea.Tick(450*time.Millisecond, func(time.Time) tea.Msg { return blinkMsg{} })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case errMsg:
		m.status = msg.err.Error()
		return m, nil
	case netClosed:
		m.status = i18n.T(m.lang, i18n.Disconnected)
		m.client = nil
		m.server = nil
		m.remoteGames = nil
		m.screen = screenMenu
		m.cursor = 0
		return m, nil
	case blinkMsg:
		if m.screen == screenInGame && m.state.GameID == "minesweeper" && !m.state.GameOver && m.minesweeperStarted() {
			m.blinkOn = !m.blinkOn
			return m, blinkCmd()
		}
		m.blinkOn = false
		return m, nil
	case netMsg:
		return m.handleNet(protocol.Envelope(msg))
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleNet(env protocol.Envelope) (tea.Model, tea.Cmd) {
	switch env.Type {
	case protocol.MsgWelcome:
		w, err := protocol.DecodeData[protocol.Welcome](env)
		if err == nil {
			m.playerID = w.PlayerID
		}
	case protocol.MsgGames:
		list, err := protocol.DecodeData[protocol.GamesList](env)
		if err == nil {
			m.remoteGames = list.Games
		}
	case protocol.MsgLobby:
		l, err := protocol.DecodeData[protocol.LobbyState](env)
		if err == nil {
			m.lobby = l
			if m.playerID == l.HostID {
				m.screen = screenLobbyHost
			} else {
				m.screen = screenLobbyJoin
			}
			m.syncSelectedGame()
		}
	case protocol.MsgState:
		st, err := protocol.DecodeData[protocol.GameState](env)
		if err == nil {
			wasStarted := m.screen == screenInGame && m.minesweeperStarted()
			m.state = st
			m.screen = screenInGame
			m.input = ""
			m.status = ""
			if st.GameID == "minesweeper" && !st.GameOver && m.minesweeperStarted() && !wasStarted {
				m.msX, m.msY = 0, 0
				m.blinkOn = true
				if m.client != nil {
					return m, tea.Batch(listenNet(m.client.In, m.client.Done), blinkCmd())
				}
				return m, blinkCmd()
			}
		}
	case protocol.MsgError:
		e, err := protocol.DecodeData[protocol.ErrorMsg](env)
		if err == nil {
			if e.Key != "" {
				m.status = i18n.T(m.lang, i18n.Key(e.Key))
			} else {
				m.status = e.Text
			}
		}
	}
	if m.client != nil {
		return m, listenNet(m.client.In, m.client.Done)
	}
	return m, nil
}

func (m *Model) syncSelectedGame() {
	for i, g := range m.games {
		if g.Info().ID == m.lobby.GameID {
			m.selectedGame = i
			return
		}
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		m.closeNet()
		return m, tea.Quit
	}

	switch m.screen {
	case screenMenu:
		return m.updateMenu(key)
	case screenSettings:
		return m.updateSettings(key)
	case screenRules:
		return m.updateRules(key)
	case screenRulesDetail:
		return m.updateRulesDetail(key)
	case screenHostSetup:
		return m.updateHostSetup(key)
	case screenJoinSetup:
		return m.updateJoinSetup(key)
	case screenLobbyHost:
		return m.updateLobbyHost(key)
	case screenLobbyJoin:
		return m.updateLobbyJoin(key)
	case screenInGame:
		return m.updateGame(key)
	}
	return m, nil
}

func (m Model) updateMenu(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.menu)-1 {
			m.cursor++
		}
	case "enter":
		switch m.menu[m.cursor] {
		case i18n.MenuHost:
			m.screen = screenHostSetup
			m.input = m.port
			m.status = ""
		case i18n.MenuJoin:
			m.screen = screenJoinSetup
			m.input = m.address
			m.status = ""
		case i18n.MenuRules:
			m.screen = screenRules
			m.cursor = 0
			m.status = ""
		case i18n.MenuSettings:
			m.screen = screenSettings
			m.cursor = 0
			m.status = ""
		case i18n.MenuQuit:
			return m, tea.Quit
		}
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateSettings(key string) (tea.Model, tea.Cmd) {
	items := []string{"lang", "name", "port"}
	switch key {
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down":
		if m.cursor < len(items)-1 {
			m.cursor++
		}
	case "left":
		if items[m.cursor] == "lang" {
			m.toggleLang()
		}
	case "right":
		if items[m.cursor] == "lang" {
			m.toggleLang()
		}
	case "enter":
		if items[m.cursor] == "lang" {
			m.toggleLang()
		}
	case "backspace", "ctrl+h":
		m.editSetting(items[m.cursor], -1, 0)
	case "esc":
		m.screen = screenMenu
		m.cursor = 0
	default:
		if len(key) == 1 {
			m.editSetting(items[m.cursor], 1, rune(key[0]))
		}
	}
	return m, nil
}

func (m *Model) toggleLang() {
	if m.lang == i18n.EN {
		m.lang = i18n.RU
	} else {
		m.lang = i18n.EN
	}
	m.reg.SetLang(m.lang)
}

func (m *Model) editSetting(item string, op int, r rune) {
	switch item {
	case "name":
		if op < 0 && len(m.name) > 0 {
			m.name = m.name[:len(m.name)-1]
		} else if op > 0 && len(m.name) < 24 {
			m.name += string(r)
		}
	case "port":
		if op < 0 && len(m.port) > 0 {
			m.port = m.port[:len(m.port)-1]
		} else if op > 0 && len(m.port) < 5 && r >= '0' && r <= '9' {
			m.port += string(r)
		}
	}
}

func (m Model) rulesCount() int {
	if len(m.remoteGames) > 0 {
		return len(m.remoteGames)
	}
	return len(m.games)
}

func (m Model) rulesNameAt(i int) string {
	if len(m.remoteGames) > 0 {
		g := m.remoteGames[i]
		if m.lang == i18n.RU {
			if g.NameRU != "" { return g.NameRU }
			if g.NameEN != "" { return g.NameEN }
			return g.ID
		}
		if g.NameEN != "" { return g.NameEN }
		if g.NameRU != "" { return g.NameRU }
		return g.ID
	}
	return m.games[i].Info().Name(m.lang)
}

func (m Model) rulesTextAt(i int) string {
	if len(m.remoteGames) > 0 {
		g := m.remoteGames[i]
		if m.lang == i18n.RU {
			if g.RulesRU != "" { return g.RulesRU }
			return g.RulesEN
		}
		if g.RulesEN != "" { return g.RulesEN }
		return g.RulesRU
	}
	return m.games[i].Info().Rules(m.lang)
}

func (m Model) rulesMetaAt(i int) (int, int, string) {
	if len(m.remoteGames) > 0 {
		g := m.remoteGames[i]
		return g.MinPlayers, g.MaxPlayers, g.ID
	}
	info := m.games[i].Info()
	return info.MinPlayers, info.MaxPlayers, info.ID
}

func (m Model) updateRules(key string) (tea.Model, tea.Cmd) {
	count := m.rulesCount()
	switch key {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < count-1 {
			m.cursor++
		}
	case "enter":
		if count > 0 {
			m.rulesGame = m.cursor
			m.screen = screenRulesDetail
		}
	case "esc":
		m.screen = screenMenu
		m.cursor = 0
	}
	return m, nil
}

func (m Model) updateRulesDetail(key string) (tea.Model, tea.Cmd) {
	if key == "esc" || key == "enter" {
		m.screen = screenRules
	}
	return m, nil
}

func (m Model) updateHostSetup(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.screen = screenMenu
		m.status = ""
	case "backspace", "ctrl+h":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	case "enter":
		port := strings.TrimSpace(m.input)
		if port == "" {
			port = "7777"
		}
		m.port = port
		return m.startHost(port)
	default:
		if len(key) == 1 && key[0] >= '0' && key[0] <= '9' && len(m.input) < 5 {
			m.input += key
		}
	}
	return m, nil
}

func (m Model) startHost(port string) (tea.Model, tea.Cmd) {
	m.reg.SetLang(m.lang)
	srv := netx.NewServer(m.reg, m.lang)
	addr, err := srv.Listen(":" + port)
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	client, err := netx.Dial("127.0.0.1:" + port)
	if err != nil {
		srv.Close()
		m.status = err.Error()
		return m, nil
	}
	m.server = srv
	m.client = client
	addrs := netx.LocalListenAddresses(port)
	if len(addrs) > 0 {
		m.status = i18n.T(m.lang, i18n.HostStarted) + " " + strings.Join(addrs, ", ")
	} else {
		m.status = i18n.T(m.lang, i18n.HostStarted) + " " + addr
	}
	if err := client.Send(protocol.MsgHello, protocol.Hello{Name: m.name, Lang: string(m.lang)}); err != nil {
		m.status = err.Error()
	}
	m.screen = screenLobbyHost
	return m, listenNet(client.In, client.Done)
}

func (m Model) updateJoinSetup(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.screen = screenMenu
		m.status = ""
	case "backspace", "ctrl+h":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	case "enter":
		addr := strings.TrimSpace(m.input)
		if addr == "" {
			m.status = i18n.T(m.lang, i18n.ErrAddressEmpty)
			return m, nil
		}
		normalized, err := netx.NormalizeAddr(addr, "7777")
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.address = normalized
		m.reg.SetLang(m.lang)
		client, err := netx.Dial(normalized)
		if err != nil {
			m.status = normalized + ": " + err.Error()
			return m, nil
		}
		m.client = client
		m.status = i18n.T(m.lang, i18n.Connecting)
		if err := client.Send(protocol.MsgHello, protocol.Hello{Name: m.name, Lang: string(m.lang)}); err != nil {
			m.status = err.Error()
		}
		m.screen = screenLobbyJoin
		return m, listenNet(client.In, client.Done)
	default:
		if isTextInput(key) {
			m.input = appendInput(m.input, key, 64)
		}
	}
	return m, nil
}

func (m Model) updateLobbyHost(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.closeNet()
		m.screen = screenMenu
		m.cursor = 0
		m.status = ""
		return m, nil
	case "left", "h":
		if len(m.games) > 0 {
			m.selectedGame--
			if m.selectedGame < 0 {
				m.selectedGame = len(m.games) - 1
			}
			m.sendSetGame()
		}
	case "right", "l":
		if len(m.games) > 0 {
			m.selectedGame = (m.selectedGame + 1) % len(m.games)
			m.sendSetGame()
		}
	case "enter":
		if m.client != nil && len(m.games) > 0 {
			gameID := m.games[m.selectedGame].Info().ID
			_ = m.client.Send(protocol.MsgStart, protocol.StartRequest{GameID: gameID})
		}
	}
	return m, nil
}

func (m *Model) sendSetGame() {
	if m.client == nil || len(m.games) == 0 {
		return
	}
	gameID := m.games[m.selectedGame].Info().ID
	_ = m.client.Send(protocol.MsgSetGame, protocol.StartRequest{GameID: gameID})
}

func (m Model) updateLobbyJoin(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.closeNet()
		m.screen = screenMenu
		m.cursor = 0
		m.status = ""
		return m, nil
	}
	return m, nil
}

func (m Model) minesweeperStarted() bool {
	if m.state.GameID != "minesweeper" {
		return false
	}
	for _, line := range m.state.Board {
		if len(line) > 4 && strings.HasPrefix(strings.TrimSpace(line), "1 ") {
			return true
		}
	}
	return false
}

func (m Model) msRows() int {
	for _, line := range m.state.Board {
		if strings.HasPrefix(line, "easy ") || strings.HasPrefix(line, "medium ") || strings.HasPrefix(line, "hard ") {
			// format: "easy 9x9, ..."
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				dim := parts[1]
				if x := strings.Index(dim, "x"); x > 0 {
					n := 0
					for i := 0; i < x; i++ {
						if dim[i] >= '0' && dim[i] <= '9' {
							n = n*10 + int(dim[i]-'0')
						}
					}
					if n > 0 {
						return n
					}
				}
			}
		}
	}
	return 0
}

func (m Model) msCols() int {
	for _, line := range m.state.Board {
		if strings.HasPrefix(line, "easy ") || strings.HasPrefix(line, "medium ") || strings.HasPrefix(line, "hard ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				dim := parts[1]
				if x := strings.Index(dim, "x"); x > 0 {
					n := 0
					for i := x + 1; i < len(dim); i++ {
						if dim[i] >= '0' && dim[i] <= '9' {
							n = n*10 + int(dim[i]-'0')
						}
					}
					if n > 0 {
						return n
					}
				}
			}
		}
	}
	return 0
}

func (m Model) updateGame(key string) (tea.Model, tea.Cmd) {
	if key == "esc" {
		if m.playerID == m.lobby.HostID && m.client != nil {
			_ = m.client.Send(protocol.MsgReturnLobby, nil)
		} else {
			m.closeNet()
			m.screen = screenMenu
			m.cursor = 0
		}
		return m, nil
	}

	if m.state.GameID == "minesweeper" && !m.state.GameOver && m.minesweeperStarted() {
		rows, cols := m.msRows(), m.msCols()
		switch key {
		case "up":
			if m.msY > 0 {
				m.msY--
			}
			return m, nil
		case "down":
			if m.msY < rows-1 {
				m.msY++
			}
			return m, nil
		case "left":
			if m.msX > 0 {
				m.msX--
			}
			return m, nil
		case "right":
			if m.msX < cols-1 {
				m.msX++
			}
			return m, nil
		case "enter":
			if m.client != nil {
				_ = m.client.Send(protocol.MsgAction, protocol.Action{Move: fmt.Sprintf("%d %d", m.msY+1, m.msX+1)})
			}
			return m, nil
		case "f", "F":
			if m.client != nil {
				_ = m.client.Send(protocol.MsgAction, protocol.Action{Move: fmt.Sprintf("F %d %d", m.msY+1, m.msX+1)})
			}
			return m, nil
		}
	}

	switch key {
	case "backspace", "ctrl+h":
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	case "enter":
		if m.client != nil && strings.TrimSpace(m.input) != "" {
			_ = m.client.Send(protocol.MsgAction, protocol.Action{Move: strings.TrimSpace(m.input)})
			m.input = ""
		}
	default:
		if len(key) == 1 && len(m.input) < 64 {
			m.input += key
		}
	}
	return m, nil
}

func (m *Model) closeNet() {
	if m.client != nil {
		_ = m.client.Close()
		m.client = nil
	}
	if m.server != nil {
		_ = m.server.Close()
		m.server = nil
	}
	m.remoteGames = nil
}


func isTextInput(key string) bool {
	if key == "" { return false }
	if len(key) == 1 { return true }
	// allow paste (multi-char) but block named keys
	blocked := []string{"up","down","left","right","enter","esc","tab","backspace","home","end","pgup","pgdown","delete","ctrl+","alt+","shift+"}
	lk := strings.ToLower(key)
	for _, b := range blocked {
		if lk == b || strings.HasPrefix(lk, b) { return false }
	}
	return true
}

func appendInput(current, key string, max int) string {
	for _, r := range key {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) { continue }
		if len([]rune(current)) >= max { break }
		current += string(r)
	}
	return current
}
func (m Model) View() string {
	var b strings.Builder
	title := lipgloss.NewStyle().Bold(true).Render(i18n.T(m.lang, i18n.AppTitle))
	b.WriteString(title + "\n")
	b.WriteString(strings.Repeat("─", 48) + "\n")

	switch m.screen {
	case screenMenu:
		m.viewMenu(&b)
	case screenSettings:
		m.viewSettings(&b)
	case screenRules:
		m.viewRules(&b)
	case screenRulesDetail:
		m.viewRulesDetail(&b)
	case screenHostSetup:
		m.viewHostSetup(&b)
	case screenJoinSetup:
		m.viewJoinSetup(&b)
	case screenLobbyHost, screenLobbyJoin:
		m.viewLobby(&b)
	case screenInGame:
		m.viewGame(&b)
	}

	if m.status != "" {
		b.WriteString("\n" + lipgloss.NewStyle().Faint(true).Render(m.status) + "\n")
	}
	return b.String()
}

func (m Model) viewMenu(b *strings.Builder) {
	for i, item := range m.menu {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(cursor + i18n.T(m.lang, item) + "\n")
	}
	b.WriteString("\n" + i18n.T(m.lang, i18n.ControlsHelp) + "\n")
}

func (m Model) viewSettings(b *strings.Builder) {
	b.WriteString(i18n.T(m.lang, i18n.SettingsTitle) + "\n\n")
	items := []struct {
		label string
		value string
	}{
		{i18n.T(m.lang, i18n.Language), i18n.LangName(m.lang)},
		{i18n.T(m.lang, i18n.PlayerName), m.name},
		{i18n.T(m.lang, i18n.Port), m.port},
	}
	for i, it := range items {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%s: %s\n", cursor, it.label, it.value))
	}
	b.WriteString("\n" + i18n.T(m.lang, i18n.ControlsHelp) + "\n")
}

func (m Model) viewRules(b *strings.Builder) {
	b.WriteString(i18n.T(m.lang, i18n.RulesTitle) + "\n\n")
	count := m.rulesCount()
	if count == 0 {
		b.WriteString(i18n.T(m.lang, i18n.NoGames) + "\n")
	}
	for i := 0; i < count; i++ {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		minP, maxP, id := m.rulesMetaAt(i)
		tag := i18n.T(m.lang, i18n.BuiltinTag)
		if strings.HasSuffix(id, "_mod") || strings.Contains(id, "mod") {
			tag = i18n.T(m.lang, i18n.ModGames)
		}
		b.WriteString(fmt.Sprintf("%s%s [%s] (%d-%d)\n", cursor, m.rulesNameAt(i), tag, minP, maxP))
	}
	b.WriteString("\n" + i18n.T(m.lang, i18n.PressEsc) + "\n")
}

func (m Model) viewRulesDetail(b *strings.Builder) {
	count := m.rulesCount()
	if m.rulesGame < 0 || m.rulesGame >= count {
		b.WriteString(i18n.T(m.lang, i18n.NoGames) + "\n")
		return
	}
	b.WriteString(i18n.T(m.lang, i18n.RulesFor) + " " + m.rulesNameAt(m.rulesGame) + "\n\n")
	b.WriteString(m.rulesTextAt(m.rulesGame) + "\n")
	b.WriteString("\n" + i18n.T(m.lang, i18n.PressEsc) + "\n")
}

func (m Model) viewHostSetup(b *strings.Builder) {
	b.WriteString(i18n.T(m.lang, i18n.HostTitle) + "\n\n")
	b.WriteString(i18n.T(m.lang, i18n.PortPrompt) + ": " + m.input + "\n")
	b.WriteString("\n" + i18n.T(m.lang, i18n.PressEnter) + " / " + i18n.T(m.lang, i18n.PressEsc) + "\n")
}

func (m Model) viewJoinSetup(b *strings.Builder) {
	b.WriteString(i18n.T(m.lang, i18n.JoinTitle) + "\n\n")
	b.WriteString(i18n.T(m.lang, i18n.JoinAddress) + ": " + m.input + "\n")
	b.WriteString("\n" + i18n.T(m.lang, i18n.PressEnter) + " / " + i18n.T(m.lang, i18n.PressEsc) + "\n")
}

func (m Model) viewLobby(b *strings.Builder) {
	b.WriteString(i18n.T(m.lang, i18n.LobbyTitle) + "\n\n")
	b.WriteString(i18n.T(m.lang, i18n.CurrentGame) + ": " + m.lobby.GameName + " (" + m.lobby.GameID + ")\n")
	b.WriteString(fmt.Sprintf("%s: %d/%d-%d\n", i18n.T(m.lang, i18n.Players), len(m.lobby.Players), m.lobby.MinPlayers, m.lobby.MaxPlayers))
	b.WriteString("\n" + i18n.T(m.lang, i18n.Players) + ":\n")
	for _, p := range m.lobby.Players {
		marker := "  "
		if p.ID == m.lobby.HostID {
			marker = "* "
		}
		you := ""
		if p.ID == m.playerID {
			you = " (" + i18n.T(m.lang, i18n.YouAre) + ")"
		}
		b.WriteString(fmt.Sprintf("%s%s%s\n", marker, p.Name, you))
	}
	b.WriteString("\n")
	if m.screen == screenLobbyHost {
		b.WriteString(i18n.T(m.lang, i18n.LobbyHelpHost) + "\n")
		if !m.lobby.CanStart {
			if len(m.lobby.Players) < m.lobby.MinPlayers {
				if m.lang == i18n.RU {
					b.WriteString(fmt.Sprintf("Нужно больше игроков для этой игры (%d/%d).\n", len(m.lobby.Players), m.lobby.MinPlayers))
				} else {
					b.WriteString(fmt.Sprintf("Need more players for this game (%d/%d).\n", len(m.lobby.Players), m.lobby.MinPlayers))
				}
			} else if len(m.lobby.Players) > m.lobby.MaxPlayers {
				if m.lang == i18n.RU {
					b.WriteString(fmt.Sprintf("Слишком много игроков для этой игры (%d/%d). Выберите другую игру или дождитесь выхода лишних игроков.\n", len(m.lobby.Players), m.lobby.MaxPlayers))
				} else {
					b.WriteString(fmt.Sprintf("Too many players for this game (%d/%d). Pick another game or wait for extra players to leave.\n", len(m.lobby.Players), m.lobby.MaxPlayers))
				}
			}
		}
	} else {
		b.WriteString(i18n.T(m.lang, i18n.LobbyHelpJoin) + "\n")
	}
}

func (m Model) viewGame(b *strings.Builder) {
	b.WriteString(m.state.GameName + "\n\n")
	for i, line := range m.state.Board {
		if m.state.GameID == "minesweeper" && m.minesweeperStarted() && i >= 2 && i < 2+m.msRows() {
			row := i - 2
			if row == m.msY {
				b.WriteString(m.renderMinesweeperRow(line) + "\n")
				continue
			}
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("\n" + m.state.StatusLine + "\n")
	if m.state.GameID == "minesweeper" && m.minesweeperStarted() && !m.state.GameOver {
				if m.lang == i18n.RU {
			b.WriteString(fmt.Sprintf("Курсор: строка %d, столбец %d\n", m.msY+1, m.msX+1))
		} else {
			b.WriteString(fmt.Sprintf("Cursor: row %d, col %d\n", m.msY+1, m.msX+1))
		}
	}
	if len(m.state.Log) > 0 {
		b.WriteString("\n")
		for _, line := range m.state.Log {
			b.WriteString("- " + line + "\n")
		}
	}
	b.WriteString("\n")
	if m.state.GameOver {
		b.WriteString(i18n.T(m.lang, i18n.ReturnLobby) + " (Esc)\n")
	} else {
		b.WriteString(m.state.Prompt + "\n")
		b.WriteString("> " + m.input + "\n")
		b.WriteString("\n" + i18n.T(m.lang, i18n.GameHelp) + "\n")
	}
}

func (m Model) renderMinesweeperRow(line string) string {
	prefixLen := 4
	col := m.msX
	start := prefixLen + col*2
	end := start + 2
	if start < 0 || end > len(line) || col < 0 || col >= m.msCols() {
		return line
	}
	cell := line[start:end]
	style := lipgloss.NewStyle().Reverse(true).Bold(true)
	if !m.blinkOn {
		style = lipgloss.NewStyle().Underline(true).Bold(true)
	}
	return line[:start] + style.Render(cell) + line[end:]
}
