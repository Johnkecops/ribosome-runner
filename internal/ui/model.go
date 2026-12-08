package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"ribosome-runner/internal/engine"
)

const tickInterval = 50 * time.Millisecond

var speedPresets = []float64{0.75, 1.0, 1.25, 1.5, 2.0}

type tickMsg time.Time

// Model integrates the game engine with Bubble Tea's Elm event loop.
type Model struct {
	Engine *engine.Engine
	Theme  Theme
	Width  int
	Height int
}

// NewModel builds a Bubble Tea Model wrapping eng.
func NewModel(eng *engine.Engine, noColor bool) Model {
	return Model{
		Engine: eng,
		Theme:  NewTheme(noColor),
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Init starts the 20 Hz game clock tick.
func (m Model) Init() tea.Cmd {
	return tickCmd()
}

// Update handles window resize events, timer ticks, and player keystrokes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tickMsg:
		m.Engine.Tick(int(tickInterval / time.Millisecond))
		return m, tickCmd()

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.Engine.Screen {
	case engine.ScreenMenu:
		return m.handleMenuKey(key)
	case engine.ScreenPlaying:
		return m.handlePlayingKey(msg)
	case engine.ScreenPaused:
		return m.handlePausedKey(key)
	case engine.ScreenLevelClear, engine.ScreenVictory:
		return m.handleLevelClearKey(key)
	case engine.ScreenGameOver:
		return m.handleGameOverKey(key)
	}
	return m, nil
}

func (m Model) handleMenuKey(key string) (tea.Model, tea.Cmd) {
	const menuRows = 4 // 0: Mode, 1: Level/Endless, 2: Speed, 3: Start
	switch key {
	case "q", "esc":
		return m, tea.Quit
	case "up", "k":
		m.Engine.MenuCursor = (m.Engine.MenuCursor + menuRows - 1) % menuRows
	case "down", "j":
		m.Engine.MenuCursor = (m.Engine.MenuCursor + 1) % menuRows
	case "left", "h":
		m.adjustMenuOption(-1)
	case "right", "l":
		m.adjustMenuOption(1)
	case "enter", " ":
		if m.Engine.MenuCursor == 3 {
			m.Engine.StartGame()
		} else {
			m.adjustMenuOption(1)
		}
	case "s":
		m.Engine.StartGame()
	}
	return m, nil
}

func (m Model) adjustMenuOption(delta int) {
	switch m.Engine.MenuCursor {
	case 0: // Mode
		next := (int(m.Engine.Mode) + delta + 3) % 3
		m.Engine.Mode = engine.GameMode(next)
	case 1: // Start Level (0..3 curated, 4 = Endless)
		totalOptions := len(m.Engine.Levels) + 1
		cur := m.Engine.LevelIdx
		if m.Engine.Endless {
			cur = len(m.Engine.Levels)
		}
		next := (cur + delta + totalOptions) % totalOptions
		if next == len(m.Engine.Levels) {
			m.Engine.Endless = true
		} else {
			m.Engine.Endless = false
			m.Engine.LevelIdx = next
		}
	case 2: // Speed
		idx := 1
		for i, sp := range speedPresets {
			if sp == m.Engine.SpeedMultiplier {
				idx = i
				break
			}
		}
		next := (idx + delta + len(speedPresets)) % len(speedPresets)
		m.Engine.SpeedMultiplier = speedPresets[next]
	}
}

func (m Model) handlePlayingKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.Engine.ShowCodonChart {
		if key == "?" || key == "h" || key == "H" || key == "esc" || key == " " {
			m.Engine.ToggleCodonChart()
		}
		return m, nil
	}

	if key == "?" {
		m.Engine.ToggleCodonChart()
		return m, nil
	}

	// Expert Mode translation phase captures alphabetic typing directly.
	if m.Engine.Mode == engine.ModeExpert && m.Engine.Phase == engine.PhaseTranslate {
		switch key {
		case "esc":
			m.Engine.TogglePause()
		case "enter":
			m.Engine.SubmitExpert()
		case "backspace":
			m.Engine.BackspaceExpert()
		default:
			if len(key) == 1 {
				m.Engine.InputExpertRune(key[0])
			}
		}
		return m, nil
	}

	switch key {
	case "h", "H":
		m.Engine.ToggleCodonChart()
	case "p", "P", " ":
		m.Engine.TogglePause()
	case "r", "R":
		m.Engine.StartGame()
	case "q", "Q", "esc":
		m.Engine.Screen = engine.ScreenMenu
	case "a", "A":
		m.Engine.InputBase('A')
	case "u", "U":
		m.Engine.InputBase('U')
	case "c", "C":
		m.Engine.InputBase('C')
	case "g", "G":
		m.Engine.InputBase('G')
	case "1":
		m.Engine.InputChoice(0)
	case "2":
		m.Engine.InputChoice(1)
	case "3":
		m.Engine.InputChoice(2)
	case "4":
		m.Engine.InputChoice(3)
	}
	return m, nil
}

func (m Model) handlePausedKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "p", "P", " ", "esc":
		m.Engine.TogglePause()
	case "?", "h", "H":
		m.Engine.ToggleCodonChart()
	case "r", "R":
		m.Engine.StartGame()
	case "m", "M":
		m.Engine.Screen = engine.ScreenMenu
	case "q", "Q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) handleLevelClearKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", " ", "n", "N":
		m.Engine.NextLevel()
	case "r", "R":
		m.Engine.StartGame()
	case "m", "M":
		m.Engine.Screen = engine.ScreenMenu
	case "q", "Q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) handleGameOverKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", " ", "r", "R":
		m.Engine.StartGame()
	case "m", "M":
		m.Engine.Screen = engine.ScreenMenu
	case "q", "Q":
		return m, tea.Quit
	}
	return m, nil
}
