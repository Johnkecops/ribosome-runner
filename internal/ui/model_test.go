package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"ribosome-runner/internal/engine"
)

func TestAllScreensRenderWithoutPanic(t *testing.T) {
	eng := engine.New(engine.Config{
		Mode:       engine.ModeStandard,
		StartLevel: 1,
		Seed:       42,
	})
	m := NewModel(eng, true)
	m.Width = 100
	m.Height = 32

	// Menu screen
	if out := m.View(); !strings.Contains(out, "RIBOSOME RUNNER") {
		t.Errorf("menu view missing title")
	}

	// Start game via menu shortcut 's'
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = next.(Model)
	if m.Engine.Screen != engine.ScreenPlaying {
		t.Fatalf("expected ScreenPlaying after pressing s")
	}
	if out := m.View(); !strings.Contains(out, "PHASE 1: TRANSCRIBE") {
		t.Errorf("playing view missing transcribe prompt")
	}

	// Toggle Codon Chart via '?'
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = next.(Model)
	if out := m.View(); !strings.Contains(out, "STANDARD GENETIC CODE") {
		t.Errorf("codon chart view missing header")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m = next.(Model)

	// Transcribe TAC -> AUG and verify translate view
	for _, r := range []rune{'a', 'u', 'g'} {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	if out := m.View(); !strings.Contains(out, "PHASE 2: TRANSLATE") {
		t.Errorf("playing view missing translate prompt")
	}

	// Small terminal notice
	m.Width = 40
	m.Height = 10
	if out := m.View(); !strings.Contains(out, "Terminal too small") {
		t.Errorf("expected resize warning for small terminal")
	}
}
