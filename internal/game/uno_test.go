package game

import (
	"strings"
	"testing"

	"langame/internal/i18n"
)

func unoTestMatch() *unoMatch {
	m := &unoMatch{
		players: []string{"p1", "p2"},
		names:   map[string]string{"p1": "Alex", "p2": "Sam"},
		hands:   map[string][]unoCard{},
		dir:     1,
		mode:    "classic",
		side:    "light",
	}
	m.top = unoCard{c: ur, v: "7"}
	m.discard = []unoCard{m.top}
	m.hands["p1"] = []unoCard{{c: ub, v: "3"}, {c: uw, v: "W"}}
	m.hands["p2"] = []unoCard{{c: uy, v: "4"}}
	return m
}

func TestUNOWildByLabelAndColor(t *testing.T) {
	cases := []struct {
		name  string
		move  string
		wantC unoColor
	}{
		{"bare W", "W", ub},
		{"play W", "play W", ub},
		{"W with RU color", "W красный", ur},
		{"W with short RU color", "W ж", uy},
		{"play W with EN color", "play W green", ug},
		{"numeric wild with RU color", "2 синий", ub},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := unoTestMatch()
			if err := m.HandleMove("p1", tc.move); err != nil {
				t.Fatalf("%q failed: %v", tc.move, err)
			}
			if m.chosen != tc.wantC {
				t.Fatalf("%q: chosen color = %q, want %q", tc.move, m.chosen, tc.wantC)
			}
			if len(m.hands["p1"]) != 1 {
				t.Fatalf("%q: wild card was not removed, hand = %v", tc.move, m.hands["p1"])
			}
		})
	}
}

func TestUNOWildPlusFourByLabel(t *testing.T) {
	m := unoTestMatch()
	m.hands["p1"] = []unoCard{{c: ub, v: "3"}, {c: uw, v: "W+4"}}
	if err := m.HandleMove("p1", "play W+4 красный"); err != nil {
		t.Fatalf("W+4 failed: %v", err)
	}
	if m.chosen != ur {
		t.Fatalf("chosen color = %q, want %q", m.chosen, ur)
	}
	if len(m.hands["p1"]) != 1 || m.hands["p1"][0].v != "3" {
		t.Fatalf("W+4 card was not removed: %v", m.hands["p1"])
	}
}

func TestUNOBadColorStillRejected(t *testing.T) {
	m := unoTestMatch()
	if err := m.HandleMove("p1", "W фиолетовый"); err == nil || !strings.Contains(err.Error(), "bad color") {
		t.Fatalf("expected bad color error, got %v", err)
	}
}

func TestUNOViewRUStatus(t *testing.T) {
	m := unoTestMatch()
	v := m.View("p1", i18n.RU)
	if !strings.Contains(v.StatusLine, "W") || !strings.Contains(v.StatusLine, "взять") {
		t.Fatalf("expected RU status with W hint, got %q", v.StatusLine)
	}
}
