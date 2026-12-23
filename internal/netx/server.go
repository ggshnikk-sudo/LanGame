package netx

import (
	"bufio"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"langame/internal/game"
	"langame/internal/i18n"
	"langame/internal/protocol"
)

func errKey(key i18n.Key) protocol.ErrorKey { return protocol.ErrorKey(key) }

func gameErrorKey(err error) i18n.Key {
	text := err.Error()
	keys := map[string]i18n.Key{
		"game is over":                                    i18n.ErrGameOver,
		"not your turn":                                   i18n.ErrNotYourTurn,
		"game not started":                                i18n.ErrGameNotStarted,
		"cell is already taken":                           i18n.ErrInvalidAction,
		"column is full":                                  i18n.ErrInvalidAction,
		"enter a cell number from 1 to 9":                 i18n.ErrInvalidAction,
		"enter a column number from 1 to 7":               i18n.ErrInvalidAction,
		"use format: heap count (example: 2 3)":           i18n.ErrInvalidAction,
		"heap and count must be numbers":                  i18n.ErrInvalidAction,
		"heap number out of range":                        i18n.ErrInvalidAction,
		"count must be at least 1":                        i18n.ErrInvalidAction,
		"not enough stones in that heap":                  i18n.ErrInvalidAction,
		"use 'roll' or 'hold'":                            i18n.ErrInvalidAction,
		"use format: e2 e4":                               i18n.ErrInvalidAction,
		"invalid square (use a1-h8)":                      i18n.ErrInvalidAction,
		"no piece on the starting square":                 i18n.ErrInvalidAction,
		"that is not your piece":                          i18n.ErrInvalidAction,
		"target square is occupied by your piece":         i18n.ErrInvalidAction,
		"illegal move for that piece":                     i18n.ErrInvalidAction,
		"castling not allowed":                            i18n.ErrInvalidAction,
		"choose difficulty: easy, medium, or hard":        i18n.ErrInvalidAction,
		"enter difficulty, cell, or flag command":         i18n.ErrInvalidAction,
		"use: ROW COL or F ROW COL":                       i18n.ErrInvalidAction,
		"cell is already revealed":                        i18n.ErrInvalidAction,
		"cell is flagged":                                 i18n.ErrInvalidAction,
		"row and column must be numbers":                  i18n.ErrInvalidAction,
		"cell out of range":                               i18n.ErrInvalidAction,
		"bad card number or card name":                    i18n.ErrUnoBadCard,
		"bad color":                                       i18n.ErrUnoBadColor,
		"card doesn't match":                              i18n.ErrUnoNoMatch,
		"commands: play <n or W> [color], draw, pass":     i18n.ErrUnoCommands,
		"use: play <n or W> [color]":                      i18n.ErrUnoCommands,
	}
	if key, ok := keys[text]; ok {
		return key
	}
	if len(text) > 10 && text[:10] == "cooldown: " {
		return i18n.ErrInvalidAction
	}
	return ""
}

type Server struct {
	ln       net.Listener
	reg      *game.Registry
	mu       sync.Mutex
	clients  map[string]*serverClient
	order    []string
	hostID   string
	gameID   string
	match    game.Match
	matchGen int
	names    map[string]string
	nextID   int
	lang     i18n.Lang
}

type serverClient struct {
	id   string
	name string
	lang i18n.Lang
	conn net.Conn
	out  chan []byte
}

func NewServer(reg *game.Registry, lang i18n.Lang) *Server {
	return &Server{
		reg:     reg,
		clients: map[string]*serverClient{},
		names:   map[string]string{},
		lang:    lang,
	}
}

func (s *Server) Listen(addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	s.ln = ln
	go s.acceptLoop()
	return ln.Addr().String(), nil
}

func LocalListenAddresses(port string) []string {
	port = strings.TrimPrefix(port, ":")
	out := []string{}
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			ip = ip.To4()
			if ip == nil {
				continue
			}
			if ip.IsLoopback() {
				continue
			}
			out = append(out, net.JoinHostPort(ip.String(), port))
		}
	}
	sort.Strings(out)
	return out
}

func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln != nil {
		return s.ln.Close()
	}
	return nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	c := &serverClient{conn: conn, out: make(chan []byte, 32)}
	go s.writeLoop(c)

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		env, err := protocol.Decode(scanner.Bytes())
		if err != nil {
			s.sendError(c, i18n.ErrInvalidMessage)
			continue
		}
		s.handleMessage(c, env)
	}
	s.dropClient(c)
}

func (s *Server) writeLoop(c *serverClient) {
	for msg := range c.out {
		_, err := c.conn.Write(msg)
		if err != nil {
			return
		}
	}
}

func (s *Server) handleMessage(c *serverClient, env protocol.Envelope) {
	switch env.Type {
	case protocol.MsgHello:
		hello, err := protocol.DecodeData[protocol.Hello](env)
		if err != nil {
			s.sendError(c, i18n.ErrInvalidHello)
			return
		}
		s.join(c, hello.Name, i18n.Lang(hello.Lang))
	case protocol.MsgStart:
		req, err := protocol.DecodeData[protocol.StartRequest](env)
		if err != nil {
			s.sendError(c, i18n.ErrInvalidStart)
			return
		}
		s.startGame(c.id, req.GameID)
	case protocol.MsgSetGame:
		req, err := protocol.DecodeData[protocol.StartRequest](env)
		if err != nil {
			s.sendError(c, i18n.ErrInvalidSetGame)
			return
		}
		s.setGame(c.id, req.GameID)
	case protocol.MsgAction:
		action, err := protocol.DecodeData[protocol.Action](env)
		if err != nil {
			s.sendError(c, i18n.ErrInvalidAction)
			return
		}
		s.handleAction(c.id, action.Move)
	case protocol.MsgReturnLobby:
		s.returnToLobby(c.id)
	case protocol.MsgLeave:
		s.dropClient(c)
	}
}

func (s *Server) join(c *serverClient, name string, lang i18n.Lang) {
	s.mu.Lock()
	if c.id != "" {
		s.mu.Unlock()
		return
	}
	if lang == "" {
		lang = s.lang
	}
	c.lang = lang
	s.nextID++
	c.id = fmt.Sprintf("p%d", s.nextID)
	if name == "" {
		name = c.id
	}
	c.name = name
	s.clients[c.id] = c
	s.order = append(s.order, c.id)
	s.names[c.id] = name
	if s.hostID == "" {
		s.hostID = c.id
	}
	if s.gameID == "" {
		games := s.reg.List()
		if len(games) > 0 {
			s.gameID = games[0].Info().ID
		}
	}
	welcome, _ := protocol.Encode(protocol.MsgWelcome, protocol.Welcome{PlayerID: c.id})
	s.enqueue(c, welcome)
	s.sendGamesLocked(c)
	s.syncMatchLangLocked()
	s.broadcastLobbyLocked()
	s.mu.Unlock()
}

func (s *Server) startGame(playerID, gameID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if playerID != s.hostID {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrHostOnlyStart)
		return
	}
	if gameID != "" {
		s.gameID = gameID
	}
	g, ok := s.reg.Get(s.gameID)
	if !ok {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrUnknownGame)
		return
	}
	if err := game.ValidatePlayerCount(g, len(s.order)); err != nil {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrInvalidStart)
		return
	}
	ids := append([]string{}, s.order...)
	match, err := g.NewMatch(ids, s.names)
	if err != nil {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrInvalidStart)
		return
	}
	s.match = match
	s.matchGen++
	gen := s.matchGen
	s.syncMatchLangLocked()
	s.broadcastStateLocked()
	if ticker, ok := match.(game.Ticker); ok {
		go s.tickLoop(gen, ticker)
	}
}

func (s *Server) handleAction(playerID, move string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.match == nil {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrGameNotStarted)
		return
	}
	if err := s.match.HandleMove(playerID, move); err != nil {
		s.sendGameErrorLocked(s.clients[playerID], err)
		return
	}
	s.broadcastStateLocked()
}

func (s *Server) tickLoop(gen int, ticker game.Ticker) {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for now := range t.C {
		s.mu.Lock()
		if s.matchGen != gen || s.match == nil {
			s.mu.Unlock()
			return
		}
		changed := ticker.Tick(now)
		s.mu.Unlock()
		if changed {
			s.mu.Lock()
			s.broadcastStateLocked()
			s.mu.Unlock()
		}
	}
}

func (s *Server) returnToLobby(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if playerID != s.hostID {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrHostOnlyLobby)
		return
	}
	s.match = nil
	s.broadcastLobbyLocked()
}

func (s *Server) dropClient(c *serverClient) {
	s.mu.Lock()
	if c.id == "" {
		s.mu.Unlock()
		c.conn.Close()
		return
	}
	if _, ok := s.clients[c.id]; !ok {
		s.mu.Unlock()
		return
	}
	delete(s.clients, c.id)
	delete(s.names, c.id)
	newOrder := make([]string, 0, len(s.order))
	for _, id := range s.order {
		if id != c.id {
			newOrder = append(newOrder, id)
		}
	}
	s.order = newOrder
	close(c.out)
	c.conn.Close()
	if s.hostID == c.id {
		if len(s.order) > 0 {
			s.hostID = s.order[0]
		} else {
			s.hostID = ""
		}
		s.match = nil
	}
	if len(s.order) == 0 {
		s.match = nil
	}
	s.broadcastLobbyLocked()
	s.mu.Unlock()
}

func (s *Server) broadcastLobbyLocked() {
	g, _ := s.reg.Get(s.gameID)
	minP, maxP, gname := 0, 0, ""
	if g != nil {
		info := g.Info()
		minP, maxP = info.MinPlayers, info.MaxPlayers
		gname = info.Name(s.lang)
	}
	players := make([]protocol.LobbyPlayer, 0, len(s.order))
	for _, id := range s.order {
		players = append(players, protocol.LobbyPlayer{ID: id, Name: s.names[id]})
	}
	state := protocol.LobbyState{
		Players:    players,
		GameID:     s.gameID,
		HostID:     s.hostID,
		MinPlayers: minP,
		MaxPlayers: maxP,
		GameName:   gname,
		CanStart:   g != nil && len(s.order) >= minP && len(s.order) <= maxP && s.match == nil,
		Status:     "lobby",
	}
	msg, err := protocol.Encode(protocol.MsgLobby, state)
	if err != nil {
		return
	}
	for _, id := range s.order {
		if c, ok := s.clients[id]; ok {
			s.enqueue(c, msg)
		}
	}
}

func (s *Server) broadcastStateLocked() {
	if s.match == nil {
		s.broadcastLobbyLocked()
		return
	}
	for _, id := range s.order {
		c, ok := s.clients[id]
		if !ok {
			continue
		}
		lang := c.lang
		if lang == "" {
			lang = s.lang
		}
		view := s.match.View(id, lang)
		msg, err := protocol.Encode(protocol.MsgState, view)
		if err != nil {
			continue
		}
		s.enqueue(c, msg)
	}
}

func (s *Server) sendError(c *serverClient, key i18n.Key) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sendErrorLocked(c, key)
}

func (s *Server) sendGamesLocked(c *serverClient) {
	if c == nil {
		return
	}
	games := s.reg.List()
	list := protocol.GamesList{Games: make([]protocol.GameInfo, 0, len(games))}
	for _, g := range games {
		info := g.Info()
		list.Games = append(list.Games, protocol.GameInfo{
			ID:         info.ID,
			MinPlayers: info.MinPlayers,
			MaxPlayers: info.MaxPlayers,
			NameEN:     info.NameEN,
			NameRU:     info.NameRU,
			RulesEN:    info.RulesEN,
			RulesRU:    info.RulesRU,
		})
	}
	msg, err := protocol.Encode(protocol.MsgGames, list)
	if err != nil {
		return
	}
	s.enqueue(c, msg)
}

func (s *Server) sendGameErrorLocked(c *serverClient, err error) {
	if key := gameErrorKey(err); key != "" {
		s.sendErrorLocked(c, key)
		return
	}
	if c == nil {
		return
	}
	msg, encErr := protocol.Encode(protocol.MsgError, protocol.ErrorMsg{Text: err.Error()})
	if encErr != nil {
		return
	}
	s.enqueue(c, msg)
}

func (s *Server) sendErrorLocked(c *serverClient, key i18n.Key) {
	if c == nil {
		return
	}
	if key == "" {
		key = i18n.ErrInvalidAction
	}
	lang := s.lang
	if c != nil && c.lang != "" {
		lang = c.lang
	}
	msg, err := protocol.Encode(protocol.MsgError, protocol.ErrorMsg{Key: errKey(key), Text: i18n.T(lang, key)})
	if err != nil {
		return
	}
	s.enqueue(c, msg)
}

// syncMatchLangLocked picks a shared word/content language for language-aware matches.
func (s *Server) syncMatchLangLocked() {
	if s.match == nil {
		return
	}
	ls, ok := s.match.(game.LangSetter)
	if !ok {
		return
	}
	lang := s.lang
	if lang != i18n.RU {
		for _, c := range s.clients {
			if c.lang == i18n.RU {
				lang = i18n.RU
				break
			}
		}
	}
	ls.SetLang(lang)
}

func (s *Server) enqueue(c *serverClient, msg []byte) {
	select {
	case c.out <- msg:
	default:
	}
}

func (s *Server) SetLang(lang i18n.Lang) {
	s.mu.Lock()
	s.lang = lang
	if s.clients[s.hostID] != nil {
		s.clients[s.hostID].lang = lang
	}
	s.syncMatchLangLocked()
	if s.match == nil {
		s.broadcastLobbyLocked()
	} else {
		s.broadcastStateLocked()
	}
	s.mu.Unlock()
}

func (s *Server) setGame(playerID, gameID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if playerID != s.hostID {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrHostOnlyChangeGame)
		return
	}
	if _, ok := s.reg.Get(gameID); !ok {
		s.sendErrorLocked(s.clients[playerID], i18n.ErrUnknownGame)
		return
	}
	s.gameID = gameID
	s.broadcastLobbyLocked()
}

func (s *Server) SetGame(gameID string) {
	s.mu.Lock()
	s.gameID = gameID
	s.broadcastLobbyLocked()
	s.mu.Unlock()
}
