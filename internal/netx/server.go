package netx

import (
	"bufio"
	"fmt"
	"net"
	"sync"

	"langame/internal/game"
	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Server struct {
	ln       net.Listener
	reg      *game.Registry
	mu       sync.Mutex
	clients  map[string]*serverClient
	order    []string
	hostID   string
	gameID   string
	match    game.Match
	names    map[string]string
	nextID   int
	lang     i18n.Lang
}

type serverClient struct {
	id   string
	name string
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
			s.sendError(c, "invalid message")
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
			s.sendError(c, "invalid hello")
			return
		}
		s.join(c, hello.Name)
	case protocol.MsgStart:
		req, err := protocol.DecodeData[protocol.StartRequest](env)
		if err != nil {
			s.sendError(c, "invalid start request")
			return
		}
		s.startGame(c.id, req.GameID)
	case protocol.MsgSetGame:
		req, err := protocol.DecodeData[protocol.StartRequest](env)
		if err != nil {
			s.sendError(c, "invalid set_game request")
			return
		}
		s.setGame(c.id, req.GameID)
	case protocol.MsgAction:
		action, err := protocol.DecodeData[protocol.Action](env)
		if err != nil {
			s.sendError(c, "invalid action")
			return
		}
		s.handleAction(c.id, action.Move)
	case protocol.MsgReturnLobby:
		s.returnToLobby(c.id)
	case protocol.MsgLeave:
		s.dropClient(c)
	}
}

func (s *Server) join(c *serverClient, name string) {
	s.mu.Lock()
	if c.id != "" {
		s.mu.Unlock()
		return
	}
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
	s.broadcastLobbyLocked()
	s.mu.Unlock()
}

func (s *Server) startGame(playerID, gameID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if playerID != s.hostID {
		s.sendErrorLocked(s.clients[playerID], "only host can start the game")
		return
	}
	if gameID != "" {
		s.gameID = gameID
	}
	g, ok := s.reg.Get(s.gameID)
	if !ok {
		s.sendErrorLocked(s.clients[playerID], "unknown game")
		return
	}
	if err := game.ValidatePlayerCount(g, len(s.order)); err != nil {
		s.sendErrorLocked(s.clients[playerID], err.Error())
		return
	}
	ids := append([]string{}, s.order...)
	match, err := g.NewMatch(ids, s.names)
	if err != nil {
		s.sendErrorLocked(s.clients[playerID], err.Error())
		return
	}
	s.match = match
	s.broadcastStateLocked()
}

func (s *Server) handleAction(playerID, move string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.match == nil {
		s.sendErrorLocked(s.clients[playerID], "game not started")
		return
	}
	if err := s.match.HandleMove(playerID, move); err != nil {
		s.sendErrorLocked(s.clients[playerID], err.Error())
		return
	}
	s.broadcastStateLocked()
}

func (s *Server) returnToLobby(playerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if playerID != s.hostID {
		s.sendErrorLocked(s.clients[playerID], "only host can return to lobby")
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
		view := s.match.View(id, s.lang)
		msg, err := protocol.Encode(protocol.MsgState, view)
		if err != nil {
			continue
		}
		s.enqueue(c, msg)
	}
}

func (s *Server) sendError(c *serverClient, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sendErrorLocked(c, message)
}

func (s *Server) sendErrorLocked(c *serverClient, message string) {
	if c == nil {
		return
	}
	msg, err := protocol.Encode(protocol.MsgError, protocol.ErrorMsg{Message: message})
	if err != nil {
		return
	}
	s.enqueue(c, msg)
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
		s.sendErrorLocked(s.clients[playerID], "only host can change game")
		return
	}
	if _, ok := s.reg.Get(gameID); !ok {
		s.sendErrorLocked(s.clients[playerID], "unknown game")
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
