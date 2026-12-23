package game

import (
	"strings"
	"testing"

	"langame/internal/i18n"
)

func TestGuessItUsesMatchLanguage(t *testing.T) {
	names := map[string]string{"p1": "alex", "p2": "sam"}
	m, err := (GuessItGame{}).NewMatch([]string{"p1", "p2"}, names)
	if err != nil {
		t.Fatal(err)
	}
	ls, ok := m.(LangSetter)
	if !ok {
		t.Fatal("GuessIt match must implement LangSetter")
	}

	ls.SetLang(i18n.RU)
	gm := m.(*guessItMatch)
	foundRU := false
	for _, w := range guessBankRU {
		if gm.word.word == w.word {
			foundRU = true
			break
		}
	}
	if !foundRU {
		t.Fatalf("expected Russian word bank for RU locale, got %q", gm.word.word)
	}

	// clue with forbidden word and its capitalized form must be masked
	clue := maskForbidden(strings.ToUpper(gm.word.forbidden[0])+" и ещё текст", append(gm.word.forbidden, gm.word.word))
	if !strings.Contains(clue, "***") || strings.Contains(strings.ToLower(clue), gm.word.forbidden[0]) {
		t.Fatalf("forbidden word was not masked: %q", clue)
	}

	ls.SetLang(i18n.EN)
	foundEN := false
	for _, w := range guessBankEN {
		if gm.word.word == w.word {
			foundEN = true
			break
		}
	}
	if !foundEN {
		t.Fatalf("expected English word bank for EN locale, got %q", gm.word.word)
	}
}
