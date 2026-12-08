package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"ribosome-runner/internal/engine"
	"ribosome-runner/internal/ui"
)

const appVersion = "1.0.0"

func main() {
	modeFlag := flag.String("mode", "standard", "game mode: standard, sprint, or expert")
	levelFlag := flag.Int("level", 1, "starting level (1-4 curated genes, 5 for endless)")
	endlessFlag := flag.Bool("endless", false, "start in Endless ORF mode")
	speedFlag := flag.Float64("speed", 1.0, "speed multiplier (0.5 to 3.0)")
	seedFlag := flag.Int64("seed", 0, "random seed for deterministic runs (0 = current time)")
	startFlag := flag.Bool("start", false, "skip main menu and start playing immediately")
	noColorFlag := flag.Bool("no-color", false, "disable ANSI colors (also respects NO_COLOR env)")
	versionFlag := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("ribosome-runner v%s\n", appVersion)
		return
	}

	mode, ok := engine.ParseMode(*modeFlag)
	if !ok {
		fmt.Fprintf(os.Stderr, "invalid --mode %q: choose standard, sprint, or expert\n", *modeFlag)
		os.Exit(2)
	}

	speed := *speedFlag
	if speed < 0.5 {
		speed = 0.5
	} else if speed > 3.0 {
		speed = 3.0
	}

	seed := *seedFlag
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	noColor := *noColorFlag || os.Getenv("NO_COLOR") != ""

	eng := engine.New(engine.Config{
		Mode:            mode,
		StartLevel:      *levelFlag,
		Endless:         *endlessFlag,
		SpeedMultiplier: speed,
		Seed:            seed,
		SkipMenu:        *startFlag,
	})

	model := ui.NewModel(eng, noColor)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "ribosome-runner error: %v\n", err)
		os.Exit(1)
	}
}
