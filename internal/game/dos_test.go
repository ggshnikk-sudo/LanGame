package game

import (
	"strings"
	"testing"

	"langame/internal/i18n"
)

func TestDOSRussianViewHasNoQuestionMarks(t *testing.T) {
	m, err := (DOSGame{}).NewMatch([]string{"p1", "p2"}, map[string]string{"p1": "Alex", "p2": "Sam"})
	if err != nil {
		t.Fatal(err)
	}
	ls, ok := m.(LangSetter)
	if !ok {
		t.Fatal("DOS match must implement LangSetter")
	}
	ls.SetLang(i18n.RU)
	v := m.View("p1", i18n.RU)
	text := strings.Join(v.Board, "\n") + "\n" + v.StatusLine + "\n" + v.Prompt + "\n" + strings.Join(v.Log, "\n")
	if strings.Contains(text, "???") {
		t.Fatalf("broken question-mark text in DOS RU view:\n%s", text)
	}
	if !strings.Contains(text, "Ваша рука:") || !strings.Contains(text, "Центр:") {
		t.Fatalf("expected Russian labels in DOS view:\n%s", text)
	}
}

func TestDOSRussianCommands(t *testing.T) {
	m, _ := (DOSGame{}).NewMatch([]string{"p1", "p2"}, map[string]string{"p1": "Alex", "p2": "Sam"})
	m.(LangSetter).SetLang(i18n.RU)
	if err := m.HandleMove("p1", "взять"); err != nil {
		t.Fatalf("RU draw command failed: %v", err)
	}
	if err := m.HandleMove("p1", "готово"); err != nil {
		t.Fatalf("RU done command failed: %v", err)
	}
}
