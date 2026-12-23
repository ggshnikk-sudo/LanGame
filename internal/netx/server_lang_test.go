package netx

import (
	"bufio"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"langame/internal/game"
	"langame/internal/protocol"
)

func readEnvelope(t *testing.T, s *bufio.Scanner, want protocol.Type) protocol.Envelope {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !s.Scan() {
			t.Fatal("connection closed")
		}
		var env protocol.Envelope
		if err := json.Unmarshal(s.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Type == want {
			return env
		}
	}
	t.Fatalf("timed out waiting for %s", want)
	return protocol.Envelope{}
}

func sendMsg(t *testing.T, conn net.Conn, typ protocol.Type, data any) {
	t.Helper()
	b, err := protocol.Encode(typ, data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
}

func TestServerPropagatesClientLocaleToGuessIt(t *testing.T) {
	reg := game.NewRegistry()
	reg.Register(game.GuessItGame{})
	srv := NewServer(reg, "ru")
	addr, err := srv.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	connect := func(name string) (net.Conn, *bufio.Scanner, string) {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		sendMsg(t, conn, protocol.MsgHello, protocol.Hello{Name: name, Lang: "ru"})
		sc := bufio.NewScanner(conn)
		env := readEnvelope(t, sc, protocol.MsgWelcome)
		w, err := protocol.DecodeData[protocol.Welcome](env)
		if err != nil {
			t.Fatal(err)
		}
		return conn, sc, w.PlayerID
	}

	c1, sc1, id1 := connect("alex")
	defer c1.Close()
	c2, sc2, _ := connect("sam")
	defer c2.Close()

	sendMsg(t, c1, protocol.MsgStart, protocol.StartRequest{GameID: "guessit"})
	env := readEnvelope(t, sc1, protocol.MsgState)
	st, err := protocol.DecodeData[protocol.GameState](env)
	if err != nil {
		t.Fatal(err)
	}
	_ = id1
	_ = sc2
	if !strings.Contains(st.StatusLine, "Вы") || !strings.Contains(strings.Join(st.Board, "\n"), "Слово:") {
		t.Fatalf("expected Russian UI, got status=%q board=%v", st.StatusLine, st.Board)
	}
	if !strings.Contains(strings.Join(st.Log, "\n"), "Раунд") {
		t.Fatalf("expected Russian log, got %v", st.Log)
	}
	// The secret word shown to the describer must be Russian (Cyrillic).
	findWord := func(state protocol.GameState) string {
		for _, line := range state.Board {
			if strings.HasPrefix(line, "Слово: ") && !strings.Contains(line, "*") {
				return strings.TrimPrefix(line, "Слово: ")
			}
		}
		return ""
	}
	word := findWord(st)
	if word == "" {
		// c1 may be the guesser; c2's view holds the word
		env = readEnvelope(t, sc2, protocol.MsgState)
		st, _ = protocol.DecodeData[protocol.GameState](env)
		word = findWord(st)
	}
	for _, r := range word {
		if r >= 'А' && r <= 'я' {
			return
		}
	}
	t.Fatalf("expected Cyrillic secret word with RU locale, got %q", word)
}
