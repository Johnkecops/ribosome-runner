package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"ribosome-runner/internal/bio"
	"ribosome-runner/internal/engine"
)

const (
	minTermWidth  = 66
	minTermHeight = 20
	frameWidth    = 74
)

// View renders the active screen for Bubble Tea.
func (m Model) View() string {
	if m.Width > 0 && (m.Width < minTermWidth || m.Height < minTermHeight) {
		return fmt.Sprintf(
			"Terminal too small (%dx%d). Please resize to at least %dx%d.\nPress Ctrl+C to quit.\n",
			m.Width, m.Height, minTermWidth, minTermHeight,
		)
	}

	var body string
	switch m.Engine.Screen {
	case engine.ScreenMenu:
		body = m.renderMenu()
	case engine.ScreenPlaying:
		if m.Engine.ShowCodonChart {
			body = m.renderCodonChart()
		} else {
			body = m.renderPlaying()
		}
	case engine.ScreenPaused:
		if m.Engine.ShowCodonChart {
			body = m.renderCodonChart()
		} else {
			body = m.renderPaused()
		}
	case engine.ScreenLevelClear:
		body = m.renderLevelClear(false)
	case engine.ScreenVictory:
		body = m.renderLevelClear(true)
	case engine.ScreenGameOver:
		body = m.renderGameOver()
	}

	if m.Width > frameWidth+4 {
		return lipgloss.PlaceHorizontal(m.Width, lipgloss.Center, body)
	}
	return body
}

func (m Model) renderMenu() string {
	t := m.Theme
	e := m.Engine

	levelLabel := "Endless ORF Mode"
	if !e.Endless && e.LevelIdx >= 0 && e.LevelIdx < len(e.Levels) {
		lvl := e.Levels[e.LevelIdx]
		levelLabel = fmt.Sprintf("Level %d: %s (%d codons)", lvl.ID, lvl.Name, lvl.CodonCount())
	}

	rows := []struct {
		label string
		value string
	}{
		{"Game Mode  ", fmt.Sprintf("< %s >", e.Mode.String())},
		{"Start Gene ", fmt.Sprintf("< %s >", levelLabel)},
		{"Speed      ", fmt.Sprintf("< %.2fx >", e.SpeedMultiplier)},
		{"           ", "[ START TRANSLATION ]"},
	}

	var menuLines strings.Builder
	for i, row := range rows {
		line := fmt.Sprintf("  %s  %s", row.label, row.value)
		if i == e.MenuCursor {
			menuLines.WriteString(t.MenuSelected.Render(">"+line[1:]) + "\n")
		} else {
			menuLines.WriteString(t.MenuItem.Render(line) + "\n")
		}
	}

	rules := strings.Join([]string{
		t.HUDLabel.Render("Central Dogma Quick Rules:"),
		fmt.Sprintf("  1. Transcribe DNA (3'->5') to mRNA (5'->3'): %s->%s  %s->%s  %s->%s  %s->%s",
			t.RenderBase('A'), t.RenderBase('U'),
			t.RenderBase('T'), t.RenderBase('A'),
			t.RenderBase('C'), t.RenderBase('G'),
			t.RenderBase('G'), t.RenderBase('C')),
		"  2. Translate each 3-base mRNA codon into its matching amino acid.",
		"  3. Press [?] during gameplay to open the 64-codon reference table.",
	}, "\n")

	content := strings.Join([]string{
		t.Title.Render("RIBOSOME RUNNER"),
		t.Subtitle.Render("Central Dogma Arcade  |  O(1) Lookup  |  O(1) Space"),
		"",
		menuLines.String(),
		rules,
		"",
		t.Footer.Render("Up/Down: Select  |  Left/Right: Change  |  Enter/S: Start  |  Q: Quit"),
	}, "\n")

	return t.Frame.Width(frameWidth).Render(content)
}

func (m Model) renderPlaying() string {
	t := m.Theme
	e := m.Engine

	// 1. HUD Header
	levelTitle := fmt.Sprintf("LVL %d: %s", e.Gene.ID, e.Gene.Name)
	if e.Endless {
		levelTitle = fmt.Sprintf("ENDLESS WAVE %d", e.EndlessWave)
	}
	progress := fmt.Sprintf("%d/%d", e.CodonIdx+1, e.Gene.CodonCount())
	hudTop := fmt.Sprintf("%s  |  %s (%s)  |  %s %s  |  %s %s",
		t.Title.Render("RIBOSOME RUNNER"),
		t.HUDValue.Render(levelTitle),
		progress,
		t.HUDLabel.Render("SCORE:"),
		t.HUDValue.Render(fmt.Sprintf("%d", e.Score)),
		t.HUDLabel.Render("COMBO:"),
		t.Combo.Render(fmt.Sprintf("x%d (%d)", e.Multiplier(), e.Combo)),
	)

	hudSub := fmt.Sprintf("%s %s   %s %.2fx   %s %.0f%%   %s",
		t.HUDLabel.Render("INTEGRITY:"),
		m.renderHearts(e.Integrity, engine.MaxIntegrity),
		t.HUDLabel.Render("SPEED:"),
		e.SpeedMultiplier,
		t.HUDLabel.Render("ACC:"),
		e.AccuracyPercent(),
		t.Dim.Render("[?] Codon Chart  [P] Pause"),
	)

	// 2. Conveyor Track (Fixed 5-codon sliding window)
	track := m.renderConveyor()

	// 3. Countdown Bar
	timerBar := m.renderTimerBar()

	// 4. Active Action Panel
	actionPanel := m.renderActionPanel()

	// 5. Polypeptide Chain
	peptideLine := m.renderPeptideChain()

	// 6. Feedback Banner
	feedbackLine := m.renderFeedback()

	// 7. Footer
	footer := t.Footer.Render("[A/U/C/G] Base  |  [1-4] Amino Acid  |  [?] Chart  |  [P] Pause  |  [R] Restart  |  [Q] Menu")
	if e.Mode == engine.ModeExpert && e.Phase == engine.PhaseTranslate {
		footer = t.Footer.Render("Type 3-letter/1-letter code + [Enter]  |  [Backspace] Delete  |  [?] Chart  |  [Esc] Pause")
	}

	sections := []string{
		hudTop,
		hudSub,
		t.Dim.Render(strings.Repeat("─", frameWidth-4)),
		track,
		timerBar,
		t.Dim.Render(strings.Repeat("─", frameWidth-4)),
		actionPanel,
		"",
		peptideLine,
		feedbackLine,
		footer,
	}

	return t.Frame.Width(frameWidth).Render(strings.Join(sections, "\n"))
}

func (m Model) renderHearts(current, max int) string {
	var sb strings.Builder
	for i := 0; i < max; i++ {
		if i < current {
			sb.WriteString(m.Theme.HeartFull.Render("♥"))
		} else {
			sb.WriteString(m.Theme.HeartEmpty.Render("♡"))
		}
	}
	return sb.String()
}

func (m Model) renderConveyor() string {
	t := m.Theme
	e := m.Engine
	slots := e.VisibleWindow()

	var boxes []string
	for _, s := range slots {
		if !s.Present {
			empty := lipgloss.NewStyle().Width(11).Align(lipgloss.Center).Render("   ···   \n   ···   ")
			boxes = append(boxes, t.Dim.Render(empty))
			continue
		}

		dnaStr := fmt.Sprintf("%s %s %s", t.RenderBase(s.DNA[0]), t.RenderBase(s.DNA[1]), t.RenderBase(s.DNA[2]))
		var rnaChars [3]string
		for j := 0; j < 3; j++ {
			if j < s.MRNAFilled {
				rnaChars[j] = t.RenderBase(s.MRNA[j])
			} else if s.IsActive && e.Phase == engine.PhaseTranscribe && j == e.BasePos {
				rnaChars[j] = t.Cursor.Render("?")
			} else {
				rnaChars[j] = t.Dim.Render("_")
			}
		}
		rnaStr := fmt.Sprintf("%s %s %s", rnaChars[0], rnaChars[1], rnaChars[2])

		tag := fmt.Sprintf("#%d", s.CodonIdx+1)
		if s.IsHighlighted {
			tag = t.HighlightBadge.Render("★MOTIF")
		} else if s.IsPast {
			tag = t.Dim.Render(s.Entry.Code3)
		}

		inner := fmt.Sprintf(" %s\n %s\n %s", dnaStr, rnaStr, tag)

		switch {
		case s.IsActive:
			boxes = append(boxes, t.ActiveBox.Render(inner))
		case s.IsPast:
			boxes = append(boxes, t.PastBox.Render(inner))
		default:
			boxes = append(boxes, t.FutureBox.Render(inner))
		}
	}

	row := lipgloss.JoinHorizontal(lipgloss.Center, boxes...)
	labels := fmt.Sprintf("  %s   |   %s",
		t.HUDLabel.Render("Top row: DNA (3'->5')"),
		t.HUDLabel.Render("Bottom row: mRNA (5'->3')"),
	)
	motifNote := ""
	if e.Gene.IsHighlighted(e.CodonIdx) && e.Gene.HighlightNote != "" {
		motifNote = "   " + t.HighlightBadge.Render("★ "+e.Gene.HighlightNote)
	}

	pointer := "               " + t.Cursor.Render("▲ ACTIVE RIBOSOME")
	return strings.Join([]string{labels + motifNote, row, pointer}, "\n")
}

func (m Model) renderTimerBar() string {
	t := m.Theme
	e := m.Engine

	ratio := 0.0
	if e.CodonTimeMs > 0 {
		ratio = float64(e.RemainingMs) / float64(e.CodonTimeMs)
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}

	const barWidth = 36
	filled := int(ratio * barWidth)
	empty := barWidth - filled

	fillStyle := t.TimerHigh
	if ratio < 0.25 {
		fillStyle = t.TimerLow
	} else if ratio < 0.50 {
		fillStyle = t.TimerMid
	}

	bar := fillStyle.Render(strings.Repeat("█", filled)) + t.TimerTrack.Render(strings.Repeat("░", empty))
	secLeft := float64(e.RemainingMs) / 1000.0
	return fmt.Sprintf("  %s [%s] %.1fs", t.HUDLabel.Render("TIME:"), bar, secLeft)
}

func (m Model) renderActionPanel() string {
	t := m.Theme
	e := m.Engine

	if e.Phase == engine.PhaseTranscribe {
		dna := e.ActiveDNABase()
		return strings.Join([]string{
			fmt.Sprintf("  %s  Transcribe DNA base %s (position %d/3)",
				t.HUDValue.Render("PHASE 1: TRANSCRIBE"),
				t.RenderBase(dna),
				e.BasePos+1),
			fmt.Sprintf("  Press %s, %s, %s, or %s   %s",
				t.RenderBase('A'), t.RenderBase('U'), t.RenderBase('C'), t.RenderBase('G'),
				t.Dim.Render("(A->U, T->A, C->G, G->C)")),
		}, "\n")
	}

	codonStr := string(e.CurrentMRNA[:])
	if e.Mode == engine.ModeExpert {
		return strings.Join([]string{
			fmt.Sprintf("  %s  Translate mRNA codon %s",
				t.HUDValue.Render("PHASE 2: TRANSLATE (EXPERT)"),
				t.Combo.Render(codonStr)),
			fmt.Sprintf("  Type 3-letter or 1-letter code: %s",
				t.MenuSelected.Render(" "+e.ExpertText()+"_ ")),
		}, "\n")
	}

	// Standard 4-choice layout (2x2 grid)
	c := e.Choices
	box := func(i int) string {
		label := fmt.Sprintf("[%d] %-4s  %s", i+1, c[i].Code3, c[i].Name)
		return t.ChoiceBox.Width(31).Render(
			t.ChoiceKey.Render(fmt.Sprintf("[%d]", i+1)) + label[3:],
		)
	}
	row1 := lipgloss.JoinHorizontal(lipgloss.Top, "  ", box(0), "  ", box(1))
	row2 := lipgloss.JoinHorizontal(lipgloss.Top, "  ", box(2), "  ", box(3))

	return strings.Join([]string{
		fmt.Sprintf("  %s  Translate mRNA codon %s (press 1-4):",
			t.HUDValue.Render("PHASE 2: TRANSLATE"),
			t.Combo.Render(codonStr)),
		row1,
		row2,
	}, "\n")
}

func (m Model) renderPeptideChain() string {
	t := m.Theme
	e := m.Engine

	if e.PeptideCount == 0 {
		return "  " + t.HUDLabel.Render("Polypeptide:") + " " + t.Dim.Render("(none yet)")
	}

	parts := make([]string, 0, e.PeptideCount)
	for i := 0; i < e.PeptideCount; i++ {
		entry := e.PeptideTail[i]
		switch {
		case entry.IsStart:
			parts = append(parts, t.PeptideStart.Render(entry.Code3))
		case entry.IsStop:
			parts = append(parts, t.PeptideStop.Render("STOP"))
		default:
			parts = append(parts, t.Peptide.Render(entry.Code3))
		}
	}

	prefix := ""
	if e.CodonsTranslated > e.PeptideCount {
		prefix = "...-"
	}
	return "  " + t.HUDLabel.Render("Polypeptide:") + " " + prefix + strings.Join(parts, "-")
}

func (m Model) renderFeedback() string {
	t := m.Theme
	e := m.Engine
	if e.FeedbackText == "" {
		return " "
	}
	switch e.FeedbackKind {
	case engine.FeedbackSuccess:
		return "  " + t.FeedbackOK.Render(e.FeedbackText)
	case engine.FeedbackError:
		return "  " + t.FeedbackErr.Render(e.FeedbackText)
	default:
		return "  " + t.FeedbackInfo.Render(e.FeedbackText)
	}
}

func (m Model) renderCodonChart() string {
	t := m.Theme
	order := [4]byte{'U', 'C', 'A', 'G'}

	var lines []string
	lines = append(lines, t.Title.Render("STANDARD GENETIC CODE (64 CODONS) — TIMER PAUSED"))
	lines = append(lines, t.Subtitle.Render("DNA->mRNA: A->U, T->A, C->G, G->C  |  AUG = Met (START)  |  UAA/UAG/UGA = STOP"))
	lines = append(lines, "")

	for _, b0 := range order {
		var rowBuf strings.Builder
		for _, b2 := range order {
			for _, b1 := range order {
				entry, _ := bio.LookupCodonBytes(b0, b1, b2)
				cell := fmt.Sprintf("%s:%-4s", entry.Codon, entry.Code3)
				switch {
				case entry.IsStart:
					cell = t.PeptideStart.Render(cell)
				case entry.IsStop:
					cell = t.PeptideStop.Render(cell)
				default:
					cell = t.Peptide.Render(cell)
				}
				rowBuf.WriteString("  " + cell + "   ")
			}
			rowBuf.WriteString("\n")
		}
		lines = append(lines, strings.TrimRight(rowBuf.String(), "\n"))
		lines = append(lines, t.Dim.Render(strings.Repeat("─", frameWidth-4)))
	}

	lines = append(lines, t.Footer.Render("Press [?], [H], [Space], or [Esc] to return to gameplay"))
	return t.Frame.Width(frameWidth).Render(strings.Join(lines, "\n"))
}

func (m Model) renderPaused() string {
	t := m.Theme
	e := m.Engine
	content := strings.Join([]string{
		t.Title.Render("PAUSED"),
		"",
		fmt.Sprintf("  Current Gene : %s", e.Gene.Name),
		fmt.Sprintf("  Score        : %d", e.Score),
		fmt.Sprintf("  Accuracy     : %.1f%%", e.AccuracyPercent()),
		"",
		t.Footer.Render("[P/Space] Resume  |  [?] Codon Chart  |  [R] Restart  |  [M] Menu  |  [Q] Quit"),
	}, "\n")
	return t.Frame.Width(frameWidth).Render(content)
}

func (m Model) renderLevelClear(victory bool) string {
	t := m.Theme
	e := m.Engine

	heading := fmt.Sprintf("GENE COMPLETE: %s", e.Gene.Name)
	nextHint := "[Enter/Space] Next Gene"
	if victory {
		heading = "ALL CURATED GENES COMPLETE!"
		nextHint = "[Enter/Space] Continue into Endless Mode"
	}

	content := strings.Join([]string{
		t.FeedbackOK.Render(heading),
		t.Subtitle.Render(e.Gene.Description),
		"",
		fmt.Sprintf("  Score            : %d  (High: %d)", e.Score, e.HighScore),
		fmt.Sprintf("  Integrity Bonus  : +%d (%d remaining)", 200*e.Integrity, e.Integrity),
		fmt.Sprintf("  Max Combo        : %d", e.MaxCombo),
		fmt.Sprintf("  Accuracy         : %.1f%%", e.AccuracyPercent()),
		"",
		m.renderPeptideChain(),
		"",
		t.Footer.Render(nextHint + "  |  [R] Replay  |  [M] Menu  |  [Q] Quit"),
	}, "\n")

	return t.Frame.Width(frameWidth).Render(content)
}

func (m Model) renderGameOver() string {
	t := m.Theme
	e := m.Engine

	content := strings.Join([]string{
		t.FeedbackErr.Render("GAME OVER — CELL INTEGRITY DEPLETED"),
		"",
		fmt.Sprintf("  Gene Reached     : %s (Codon %d/%d)", e.Gene.Name, e.CodonIdx+1, e.Gene.CodonCount()),
		fmt.Sprintf("  Final Score      : %d  (High: %d)", e.Score, e.HighScore),
		fmt.Sprintf("  Codons Completed : %d", e.CodonsTranslated),
		fmt.Sprintf("  Max Combo        : %d", e.MaxCombo),
		fmt.Sprintf("  Accuracy         : %.1f%%", e.AccuracyPercent()),
		"",
		t.Footer.Render("[Enter/R] Try Again  |  [M] Main Menu  |  [Q] Quit"),
	}, "\n")

	return t.Frame.Width(frameWidth).Render(content)
}
