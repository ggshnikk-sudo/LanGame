package mods

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"

	"langame/internal/game"
	"langame/internal/i18n"
	"langame/internal/protocol"
)

const modCallTimeout = 2 * time.Second

func newSandboxState() *lua.LState {
	L := lua.NewState(lua.Options{SkipOpenLibs: true})
	for _, pair := range []struct {
		name string
		fn   lua.LGFunction
	}{
		{lua.BaseLibName, lua.OpenBase},
		{lua.TabLibName, lua.OpenTable},
		{lua.StringLibName, lua.OpenString},
		{lua.MathLibName, lua.OpenMath},
		{lua.CoroutineLibName, lua.OpenCoroutine},
	} {
		L.Push(L.NewFunction(pair.fn))
		L.Push(lua.LString(pair.name))
		L.Call(1, 0)
	}
	for _, name := range []string{"dofile", "loadfile", "load", "collectgarbage"} {
		L.SetGlobal(name, lua.LNil)
	}
	L.SetGlobal("print", L.NewFunction(func(*lua.LState) int { return 0 }))
	return L
}

func withTimeout(L *lua.LState, fn func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), modCallTimeout)
	L.SetContext(ctx)
	err := fn()
	cancel()
	L.RemoveContext()
	return err
}

func LoadDir(dir string, reg *game.Registry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".lua") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		g, err := loadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		reg.Register(g)
	}
	return nil
}

func loadFile(path string) (game.Game, error) {
	L := newSandboxState()
	if err := withTimeout(L, func() error { return L.DoFile(path) }); err != nil {
		L.Close()
		return nil, err
	}
	v := L.Get(-1)
	tbl, ok := v.(*lua.LTable)
	if !ok {
		L.Close()
		return nil, fmt.Errorf("mod must return a table")
	}
	info, err := readInfo(tbl)
	if err != nil {
		L.Close()
		return nil, err
	}
	// Keep state for this mod in its own Lua VM. Calls are serialized by the server.
	return &luaGame{info: info, state: L, def: tbl}, nil
}

func readInfo(tbl *lua.LTable) (game.Info, error) {
	info := game.Info{
		ID:         tbl.RawGetString("id").String(),
		NameEN:     tbl.RawGetString("name_en").String(),
		NameRU:     tbl.RawGetString("name_ru").String(),
		RulesEN:    tbl.RawGetString("rules_en").String(),
		RulesRU:    tbl.RawGetString("rules_ru").String(),
		MinPlayers: int(luaToNumber(tbl.RawGetString("min_players"))),
		MaxPlayers: int(luaToNumber(tbl.RawGetString("max_players"))),
	}
	if info.ID == "" || info.ID == "nil" {
		return info, fmt.Errorf("mod id is required")
	}
	if info.NameEN == "nil" {
		info.NameEN = ""
	}
	if info.NameRU == "nil" {
		info.NameRU = ""
	}
	if info.RulesEN == "nil" {
		info.RulesEN = ""
	}
	if info.RulesRU == "nil" {
		info.RulesRU = ""
	}
	if info.MinPlayers < 1 {
		info.MinPlayers = 2
	}
	if info.MaxPlayers < info.MinPlayers {
		info.MaxPlayers = info.MinPlayers
	}
	return info, nil
}

type luaGame struct {
	info  game.Info
	state *lua.LState
	def   *lua.LTable
	lang  i18n.Lang
}

func (g *luaGame) Info() game.Info { return g.info }

func (g *luaGame) SetLang(lang i18n.Lang) { g.lang = lang }

func (g *luaGame) NewMatch(playerIDs []string, names map[string]string) (game.Match, error) {
	fn := g.def.RawGetString("new_match")
	if fn.Type() != lua.LTFunction {
		return nil, fmt.Errorf("mod %s: new_match function is required", g.info.ID)
	}
	players := g.state.NewTable()
	for _, id := range playerIDs {
		players.Append(lua.LString(id))
	}
	nameTbl := g.state.NewTable()
	for k, v := range names {
		nameTbl.RawSetString(k, lua.LString(v))
	}
	if g.lang != "" {
		g.def.RawSetString("lang", lua.LString(string(g.lang)))
	}
	if err := withTimeout(g.state, func() error {
		return g.state.CallByParam(lua.P{Fn: fn, NRet: 2, Protect: true}, players, nameTbl)
	}); err != nil {
		return nil, err
	}
	errVal := g.state.Get(-1)
	matchVal := g.state.Get(-2)
	g.state.Pop(2)
	if errVal.Type() != lua.LTNil {
		return nil, fmt.Errorf("%s", errVal.String())
	}
	tbl, ok := matchVal.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("new_match must return a match table")
	}
	return &luaMatch{gameID: g.info.ID, gameName: g.info, state: g.state, tbl: tbl}, nil
}

type luaMatch struct {
	gameID   string
	gameName game.Info
	state    *lua.LState
	tbl      *lua.LTable
	lang     i18n.Lang
	lastTick time.Time
}

func (m *luaMatch) SetLang(lang i18n.Lang) {
	if m.tbl == nil {
		return
	}
	m.lang = lang
	m.tbl.RawSetString("lang", lua.LString(string(lang)))
	fn := m.tbl.RawGetString("set_lang")
	if fn.Type() != lua.LTFunction {
		return
	}
	_ = withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}, m.tbl, lua.LString(string(lang)))
	})
}

func (m *luaMatch) Tick(now time.Time) bool {
	m.lastTick = now
	fn := m.tbl.RawGetString("tick")
	if fn.Type() != lua.LTFunction {
		return false
	}
	if err := withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, m.tbl, lua.LNumber(now.UnixNano()/int64(time.Millisecond)))
	}); err != nil {
		return false
	}
	ret := m.state.Get(-1)
	m.state.Pop(1)
	return luaBool(ret)
}

func (m *luaMatch) HandleMove(playerID, move string) error {
	fn := m.tbl.RawGetString("handle_move")
	if fn.Type() != lua.LTFunction {
		return fmt.Errorf("mod match has no handle_move")
	}
	if err := withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, m.tbl, lua.LString(playerID), lua.LString(move))
	}); err != nil {
		return err
	}
	ret := m.state.Get(-1)
	m.state.Pop(1)
	if ret.Type() == lua.LTNil {
		return nil
	}
	if b, ok := ret.(lua.LBool); ok && bool(b) {
		return nil
	}
	if ret.Type() == lua.LTString {
		s := ret.String()
		if s == "" || s == "ok" {
			return nil
		}
		return fmt.Errorf("%s", s)
	}
	return nil
}

func (m *luaMatch) View(playerID string, lang i18n.Lang) protocol.GameState {
	fn := m.tbl.RawGetString("view")
	view := protocol.GameState{GameID: m.gameID, GameName: m.gameName.Name(lang)}
	if fn.Type() != lua.LTFunction {
		view.StatusLine = i18n.T(lang, i18n.ErrModViewMissing)
		return view
	}
	if err := withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, m.tbl, lua.LString(playerID), lua.LString(string(lang)))
	}); err != nil {
		view.StatusLine = i18n.T(lang, i18n.Error) + ": " + err.Error()
		return view
	}
	ret := m.state.Get(-1)
	m.state.Pop(1)
	tbl, ok := ret.(*lua.LTable)
	if !ok {
		view.StatusLine = i18n.T(lang, i18n.ErrModViewInvalid)
		return view
	}
	view.Board = luaStringSlice(tbl.RawGetString("board"))
	view.StatusLine = luaString(tbl.RawGetString("status_line"))
	view.Prompt = luaString(tbl.RawGetString("prompt"))
	view.YourTurn = luaBool(tbl.RawGetString("your_turn"))
	view.GameOver = luaBool(tbl.RawGetString("game_over"))
	view.Winner = luaString(tbl.RawGetString("winner"))
	view.Log = luaStringSlice(tbl.RawGetString("log"))
	view.ActiveID = luaString(tbl.RawGetString("active_id"))
	view.GameName = m.gameName.Name(lang)
	return view
}

func (m *luaMatch) ActivePlayer() string {
	fn := m.tbl.RawGetString("active_player")
	if fn.Type() != lua.LTFunction {
		return ""
	}
	if err := withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, m.tbl)
	}); err != nil {
		return ""
	}
	ret := m.state.Get(-1)
	m.state.Pop(1)
	return luaString(ret)
}

func (m *luaMatch) IsOver() bool {
	fn := m.tbl.RawGetString("is_over")
	if fn.Type() != lua.LTFunction {
		return false
	}
	if err := withTimeout(m.state, func() error {
		return m.state.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, m.tbl)
	}); err != nil {
		return false
	}
	ret := m.state.Get(-1)
	m.state.Pop(1)
	return luaBool(ret)
}

func luaToNumber(v lua.LValue) float64 {
	if n, ok := v.(lua.LNumber); ok {
		return float64(n)
	}
	return 0
}

func luaString(v lua.LValue) string {
	if v.Type() == lua.LTNil {
		return ""
	}
	s := v.String()
	if s == "nil" {
		return ""
	}
	return s
}

func luaBool(v lua.LValue) bool {
	if b, ok := v.(lua.LBool); ok {
		return bool(b)
	}
	return false
}

func luaStringSlice(v lua.LValue) []string {
	tbl, ok := v.(*lua.LTable)
	if !ok {
		return nil
	}
	out := []string{}
	tbl.ForEach(func(_, val lua.LValue) {
		out = append(out, luaString(val))
	})
	return out
}
