package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"langame/internal/game"
	"langame/internal/mods"
	"langame/internal/ui"
)

func main() {
	initConsole()
	reg := game.NewRegistry()
	reg.Register(game.TicTacToe{})
	reg.Register(game.Connect4{})
	reg.Register(game.Nim{})
	reg.Register(game.Pig{})
	reg.Register(game.Chess{})
	reg.Register(game.Minesweeper{})
	reg.Register(game.SeaBattleGame{})
	reg.Register(game.LiarsDeckGame{})
	reg.Register(game.UNOGame{})
	reg.Register(game.DOSGame{})
	reg.Register(game.DurakGame{})
	reg.Register(game.GuessItGame{})

	if err := mods.LoadDir(modsDir(), reg); err != nil {
		fmt.Fprintln(os.Stderr, "mod load error:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(ui.New(reg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func modsDir() string {
	dir := "mods"
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Join(filepath.Dir(exe), "mods")
		if info, statErr := os.Stat(exeDir); statErr == nil && info.IsDir() {
			dir = exeDir
		} else if _, statErr := os.Stat("mods"); statErr != nil {
			dir = exeDir
		}
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}
