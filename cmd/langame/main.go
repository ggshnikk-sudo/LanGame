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
	reg := game.NewRegistry()
	reg.Register(game.TicTacToe{})
	reg.Register(game.Connect4{})
	reg.Register(game.Nim{})
	reg.Register(game.Pig{})
	reg.Register(game.Chess{})
	reg.Register(game.Minesweeper{})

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
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Join(filepath.Dir(exe), "mods")
		if info, statErr := os.Stat(dir); statErr == nil && info.IsDir() {
			return dir
		}
	}
	return "mods"
}
