package protocol

import "encoding/json"

type Type string

const (
	MsgHello       Type = "hello"
	MsgWelcome     Type = "welcome"
	MsgLobby       Type = "lobby"
	MsgStart       Type = "start"
	MsgAction      Type = "action"
	MsgState       Type = "state"
	MsgError       Type = "error"
	MsgLeave       Type = "leave"
	MsgReturnLobby Type = "return_lobby"
	MsgSetGame     Type = "set_game"
	MsgGames       Type = "games"
)

type Envelope struct {
	Type Type            `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

type ErrorKey string

type Hello struct {
	Name string `json:"name"`
	Lang string `json:"lang,omitempty"`
}

type Welcome struct {
	PlayerID string `json:"player_id"`
}

type LobbyPlayer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type LobbyState struct {
	Players     []LobbyPlayer `json:"players"`
	GameID      string        `json:"game_id"`
	HostID      string        `json:"host_id"`
	MinPlayers  int           `json:"min_players"`
	MaxPlayers  int           `json:"max_players"`
	GameName    string        `json:"game_name"`
	CanStart    bool          `json:"can_start"`
	Status      string        `json:"status"`
}

type GameInfo struct {
	ID         string `json:"id"`
	MinPlayers int    `json:"min_players"`
	MaxPlayers int    `json:"max_players"`
	NameEN     string `json:"name_en"`
	NameRU     string `json:"name_ru"`
	RulesEN    string `json:"rules_en"`
	RulesRU    string `json:"rules_ru"`
}

type GamesList struct {
	Games []GameInfo `json:"games"`
}

type StartRequest struct {
	GameID string `json:"game_id"`
}

type Action struct {
	Move string `json:"move"`
}

type ErrorMsg struct {
	Key  ErrorKey `json:"key"`
	Text string   `json:"text"`
}

type GameState struct {
	GameID      string   `json:"game_id"`
	GameName    string   `json:"game_name"`
	Board       []string `json:"board"`
	StatusLine  string   `json:"status_line"`
	Prompt      string   `json:"prompt"`
	YourTurn    bool     `json:"your_turn"`
	GameOver    bool     `json:"game_over"`
	Winner      string   `json:"winner,omitempty"`
	Choices     []string `json:"choices,omitempty"`
	Log         []string `json:"log,omitempty"`
	ActiveID    string   `json:"active_id,omitempty"`
}

func Encode(t Type, v any) ([]byte, error) {
	var raw json.RawMessage
	if v != nil {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		raw = b
	}
	env := Envelope{Type: t, Data: raw}
	b, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func Decode(b []byte) (Envelope, error) {
	var env Envelope
	err := json.Unmarshal(b, &env)
	return env, err
}

func DecodeData[T any](env Envelope) (T, error) {
	var v T
	if len(env.Data) == 0 {
		return v, nil
	}
	err := json.Unmarshal(env.Data, &v)
	return v, err
}
