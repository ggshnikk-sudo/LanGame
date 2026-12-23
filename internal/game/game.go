package game

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"langame/internal/i18n"
	"langame/internal/protocol"
)

type Info struct {
	ID      string
	MinPlayers int
	MaxPlayers int
	NameEN  string
	NameRU  string
	RulesEN string
	RulesRU string
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (i Info) Name(lang i18n.Lang) string {
	if lang == i18n.RU {
		return firstNonEmpty(i.NameRU, i.NameEN, i.ID)
	}
	return firstNonEmpty(i.NameEN, i.NameRU, i.ID)
}

func (i Info) Rules(lang i18n.Lang) string {
	if lang == i18n.RU {
		return firstNonEmpty(i.RulesRU, i.RulesEN)
	}
	return firstNonEmpty(i.RulesEN, i.RulesRU)
}

type Match interface {
	HandleMove(playerID, move string) error
	View(playerID string, lang i18n.Lang) protocol.GameState
	ActivePlayer() string
	IsOver() bool
}

type Ticker interface {
	Tick(now time.Time) bool
}

// LangSetter is implemented by matches whose content depends on UI language.
type LangSetter interface {
	SetLang(lang i18n.Lang)
}

type Game interface {
	Info() Info
	NewMatch(playerIDs []string, names map[string]string) (Match, error)
}

type Registry struct {
	mu    sync.RWMutex
	games map[string]Game
	order []string
}

func NewRegistry() *Registry {
	return &Registry{games: map[string]Game{}}
}

func (r *Registry) Register(g Game) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := g.Info().ID
	if _, exists := r.games[id]; !exists {
		r.order = append(r.order, id)
	}
	r.games[id] = g
}

func (r *Registry) Get(id string) (Game, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.games[id]
	return g, ok
}

func (r *Registry) List() []Game {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Game, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.games[id])
	}
	return out
}

func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := append([]string{}, r.order...)
	sort.Strings(out)
	return out
}

func (r *Registry) SetLang(lang i18n.Lang) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, g := range r.games {
		if ls, ok := g.(LangSetter); ok {
			ls.SetLang(lang)
		}
	}
}

func ValidatePlayerCount(g Game, n int) error {
	info := g.Info()
	if n < info.MinPlayers || n > info.MaxPlayers {
		return fmt.Errorf("player count %d not in range %d-%d", n, info.MinPlayers, info.MaxPlayers)
	}
	return nil
}
