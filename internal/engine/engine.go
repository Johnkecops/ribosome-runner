package engine

import (
	"fmt"
	"math/rand"

	"ribosome-runner/internal/bio"
)

// Engine runs the Ribosome Runner simulation with O(1) time per step and
// O(1) auxiliary memory.
type Engine struct {
	// Configuration
	Levels          []bio.Gene
	Mode            GameMode
	Endless         bool
	SpeedMultiplier float64
	rng             *rand.Rand

	// Menu selection state
	MenuCursor int // 0: Mode, 1: Start Level / Endless, 2: Start Game

	// Active run state
	Screen           ScreenState
	LevelIdx         int // 0..len(Levels)-1 for campaign; wave counter in endless.
	EndlessWave      int
	Gene             bio.Gene
	CodonIdx         int
	BasePos          int // 0..2 within active codon
	Phase            StepPhase
	CurrentMRNA      [3]byte
	Choices          [4]bio.AminoAcidInfo
	CorrectChoiceIdx int
	ExpertBuf        [16]byte
	ExpertLen        int

	// Timer
	CodonTimeMs int
	RemainingMs int

	// Score, combo, integrity, statistics
	Score            int
	HighScore        int
	Combo            int
	MaxCombo         int
	Integrity        int
	TotalInputs      int
	CorrectInputs    int
	CodonsTranslated int
	ShowCodonChart   bool

	// Fixed-size O(1) polypeptide display tail (ring-shifted when full)
	PeptideTail  [MaxPeptideTail]bio.CodonEntry
	PeptideCount int

	// Transient feedback
	FeedbackText  string
	FeedbackKind  FeedbackKind
	FeedbackTTLMs int
}

// New creates a ready-to-run Engine from Config.
func New(cfg Config) *Engine {
	speed := cfg.SpeedMultiplier
	if speed <= 0 {
		speed = 1.0
	}
	levels := bio.BuiltinLevels()
	e := &Engine{
		Levels:          levels,
		Mode:            cfg.Mode,
		Endless:         cfg.Endless,
		SpeedMultiplier: speed,
		rng:             rand.New(rand.NewSource(cfg.Seed)),
		Screen:          ScreenMenu,
		Integrity:       MaxIntegrity,
	}

	if cfg.StartLevel >= 1 && cfg.StartLevel <= len(levels) {
		e.LevelIdx = cfg.StartLevel - 1
	} else if cfg.StartLevel > len(levels) {
		e.Endless = true
	}

	if cfg.SkipMenu {
		e.StartGame()
	}
	return e
}

// StartGame resets run stats and loads the selected level or Endless wave 1.
func (e *Engine) StartGame() {
	e.Score = 0
	e.Combo = 0
	e.MaxCombo = 0
	e.Integrity = MaxIntegrity
	e.TotalInputs = 0
	e.CorrectInputs = 0
	e.CodonsTranslated = 0
	e.ShowCodonChart = false
	e.ClearFeedback()

	if e.Endless {
		e.EndlessWave = 1
		e.loadGene(bio.GenerateORF(e.rng, 7, e.EndlessWave))
	} else {
		if e.LevelIdx < 0 || e.LevelIdx >= len(e.Levels) {
			e.LevelIdx = 0
		}
		e.loadGene(e.Levels[e.LevelIdx])
	}
	e.Screen = ScreenPlaying
}

// NextLevel advances to the next curated level or next Endless wave.
func (e *Engine) NextLevel() {
	if e.Endless {
		e.EndlessWave++
		codingCodons := 7 + e.EndlessWave*2
		if codingCodons > 25 {
			codingCodons = 25
		}
		e.loadGene(bio.GenerateORF(e.rng, codingCodons, e.EndlessWave))
		e.Screen = ScreenPlaying
		return
	}

	if e.LevelIdx+1 < len(e.Levels) {
		e.LevelIdx++
		e.loadGene(e.Levels[e.LevelIdx])
		e.Screen = ScreenPlaying
		return
	}

	// Campaign finished; allow continuing into Endless mode.
	e.Endless = true
	e.EndlessWave = 1
	e.loadGene(bio.GenerateORF(e.rng, 9, e.EndlessWave))
	e.Screen = ScreenPlaying
}

func (e *Engine) loadGene(g bio.Gene) {
	e.Gene = g
	e.CodonIdx = 0
	e.PeptideCount = 0
	e.prepareCodon()
}

func (e *Engine) prepareCodon() {
	e.BasePos = 0
	e.Phase = PhaseTranscribe
	e.CurrentMRNA = [3]byte{}
	e.ExpertLen = 0

	baseMs := float64(e.Gene.BaseCodonTimeMs)
	if e.Mode == ModeSprint {
		baseMs *= 0.65
	} else if e.Mode == ModeExpert {
		baseMs *= 1.35
	}
	scaled := int(baseMs / e.SpeedMultiplier)
	if scaled < 2200 {
		scaled = 2200
	}
	e.CodonTimeMs = scaled
	e.RemainingMs = scaled
}

// Multiplier returns the active combo multiplier (1x to 5x).
func (e *Engine) Multiplier() int {
	m := 1 + e.Combo/5
	if m > 5 {
		return 5
	}
	return m
}

// AccuracyPercent returns player accuracy from 0.0 to 100.0.
func (e *Engine) AccuracyPercent() float64 {
	if e.TotalInputs == 0 {
		return 100.0
	}
	return float64(e.CorrectInputs) * 100.0 / float64(e.TotalInputs)
}

// ActiveDNABase returns the current DNA template base awaiting transcription.
func (e *Engine) ActiveDNABase() byte {
	idx := e.CodonIdx*3 + e.BasePos
	if idx < 0 || idx >= len(e.Gene.DNATemplate) {
		return 0
	}
	return e.Gene.DNATemplate[idx]
}

// ActiveCodonEntry returns the expected CodonEntry for the current codon in O(1).
func (e *Engine) ActiveCodonEntry() (bio.CodonEntry, bool) {
	baseIdx := e.CodonIdx * 3
	if baseIdx+2 >= len(e.Gene.DNATemplate) {
		return bio.CodonEntry{}, false
	}
	b0, ok0 := bio.TranscribeBase(e.Gene.DNATemplate[baseIdx])
	b1, ok1 := bio.TranscribeBase(e.Gene.DNATemplate[baseIdx+1])
	b2, ok2 := bio.TranscribeBase(e.Gene.DNATemplate[baseIdx+2])
	if !ok0 || !ok1 || !ok2 {
		return bio.CodonEntry{}, false
	}
	return bio.LookupCodonBytes(b0, b1, b2)
}

// Tick advances the game clock by dtMs milliseconds in O(1) time with 0 allocations.
func (e *Engine) Tick(dtMs int) {
	if dtMs <= 0 {
		return
	}
	if e.FeedbackTTLMs > 0 {
		e.FeedbackTTLMs -= dtMs
		if e.FeedbackTTLMs <= 0 {
			e.FeedbackTTLMs = 0
			e.FeedbackKind = FeedbackNone
			e.FeedbackText = ""
		}
	}
	if e.Screen != ScreenPlaying || e.ShowCodonChart {
		return
	}

	e.RemainingMs -= dtMs
	if e.RemainingMs <= 0 {
		e.handleTimeout()
	}
}

func (e *Engine) handleTimeout() {
	e.TotalInputs++
	e.Combo = 0
	e.Integrity--
	e.setFeedback("Ribosome stalled! Codon timed out (-1 Integrity)", FeedbackError, 1800)

	if e.Integrity <= 0 {
		e.triggerGameOver()
		return
	}

	// Auto-advance past the missed codon so the player does not get stuck.
	if entry, ok := e.ActiveCodonEntry(); ok {
		e.pushPeptide(entry)
	}
	e.advanceCodon()
}

// InputBase handles an mRNA nucleotide key ('A', 'U', 'C', 'G') during transcription.
func (e *Engine) InputBase(rnaBase byte) {
	if e.Screen != ScreenPlaying || e.Phase != PhaseTranscribe {
		return
	}
	// Normalize lowercase to uppercase.
	if rnaBase >= 'a' && rnaBase <= 'z' {
		rnaBase -= 'a' - 'A'
	}
	if _, ok := bio.RNABaseIndex(rnaBase); !ok {
		return
	}

	dnaBase := e.ActiveDNABase()
	expected, ok := bio.TranscribeBase(dnaBase)
	if !ok {
		return
	}

	e.TotalInputs++
	if rnaBase != expected {
		e.Combo = 0
		e.Integrity--
		e.setFeedback(
			fmt.Sprintf("Mismatch! DNA %c pairs with mRNA %c (not %c)", dnaBase, expected, rnaBase),
			FeedbackError,
			1600,
		)
		if e.Integrity <= 0 {
			e.triggerGameOver()
		}
		return
	}

	e.CorrectInputs++
	e.Combo++
	if e.Combo > e.MaxCombo {
		e.MaxCombo = e.Combo
	}
	e.addScore(10 * e.Multiplier())
	e.CurrentMRNA[e.BasePos] = rnaBase
	e.BasePos++

	if e.BasePos < 3 {
		return
	}

	// Completed 3-base codon transcription.
	entry, _ := bio.LookupCodonBytes(e.CurrentMRNA[0], e.CurrentMRNA[1], e.CurrentMRNA[2])

	if e.Mode == ModeSprint {
		e.pushPeptide(entry)
		e.CodonsTranslated++
		e.setFeedback(fmt.Sprintf("%s -> %s (%s)", entry.Codon, entry.Code3, entry.Name), FeedbackSuccess, 1100)
		e.advanceCodon()
		return
	}

	e.Phase = PhaseTranslate
	if e.Mode == ModeStandard {
		e.populateChoices(entry)
	}
	e.setFeedback(fmt.Sprintf("Codon %s ready! Translate it.", entry.Codon), FeedbackInfo, 1200)
}

// InputChoice handles keys 1..4 (choiceIdx 0..3) in Standard Mode translation phase.
func (e *Engine) InputChoice(choiceIdx int) {
	if e.Screen != ScreenPlaying || e.Phase != PhaseTranslate || e.Mode != ModeStandard {
		return
	}
	if choiceIdx < 0 || choiceIdx >= 4 {
		return
	}

	entry, ok := bio.LookupCodonBytes(e.CurrentMRNA[0], e.CurrentMRNA[1], e.CurrentMRNA[2])
	if !ok {
		return
	}

	e.TotalInputs++
	if choiceIdx != e.CorrectChoiceIdx {
		chosen := e.Choices[choiceIdx]
		e.Combo = 0
		e.Integrity--
		e.setFeedback(
			fmt.Sprintf("Missense! %s is not %s (try again)", entry.Codon, chosen.Code3),
			FeedbackError,
			1600,
		)
		if e.Integrity <= 0 {
			e.triggerGameOver()
		}
		return
	}

	e.completeTranslation(entry)
}

// InputExpertRune appends a character to the Expert Mode answer buffer.
func (e *Engine) InputExpertRune(r byte) {
	if e.Screen != ScreenPlaying || e.Phase != PhaseTranslate || e.Mode != ModeExpert {
		return
	}
	if e.ExpertLen >= len(e.ExpertBuf) {
		return
	}
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '*' {
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		e.ExpertBuf[e.ExpertLen] = r
		e.ExpertLen++
	}
}

// BackspaceExpert removes the last character in the Expert Mode buffer.
func (e *Engine) BackspaceExpert() {
	if e.Screen != ScreenPlaying || e.Phase != PhaseTranslate || e.Mode != ModeExpert {
		return
	}
	if e.ExpertLen > 0 {
		e.ExpertLen--
	}
}

// SubmitExpert checks the typed Expert Mode amino acid code.
func (e *Engine) SubmitExpert() {
	if e.Screen != ScreenPlaying || e.Phase != PhaseTranslate || e.Mode != ModeExpert {
		return
	}
	if e.ExpertLen == 0 {
		return
	}

	entry, ok := bio.LookupCodonBytes(e.CurrentMRNA[0], e.CurrentMRNA[1], e.CurrentMRNA[2])
	if !ok {
		return
	}

	answer := string(e.ExpertBuf[:e.ExpertLen])
	e.TotalInputs++

	if !bio.MatchAminoAcidInput(answer, entry) {
		e.Combo = 0
		e.Integrity--
		e.ExpertLen = 0
		e.setFeedback(
			fmt.Sprintf("Wrong amino acid! %s is not %s", entry.Codon, answer),
			FeedbackError,
			1600,
		)
		if e.Integrity <= 0 {
			e.triggerGameOver()
		}
		return
	}

	e.completeTranslation(entry)
}

func (e *Engine) completeTranslation(entry bio.CodonEntry) {
	e.CorrectInputs++
	e.Combo++
	if e.Combo > e.MaxCombo {
		e.MaxCombo = e.Combo
	}
	pts := 50 * e.Multiplier()
	e.addScore(pts)
	e.pushPeptide(entry)
	e.CodonsTranslated++

	label := entry.Code3
	if entry.IsStart {
		label = "Met (START)"
	} else if entry.IsStop {
		label = "STOP"
	}
	e.setFeedback(fmt.Sprintf("%s -> %s! +%d", entry.Codon, label, pts), FeedbackSuccess, 1400)
	e.advanceCodon()
}

func (e *Engine) advanceCodon() {
	e.CodonIdx++
	if e.CodonIdx >= e.Gene.CodonCount() {
		bonus := 200 * e.Integrity
		e.addScore(bonus)
		if !e.Endless && e.LevelIdx == len(e.Levels)-1 {
			e.Screen = ScreenVictory
		} else {
			e.Screen = ScreenLevelClear
		}
		return
	}
	e.prepareCodon()
}

func (e *Engine) triggerGameOver() {
	e.Integrity = 0
	e.Screen = ScreenGameOver
	if e.Score > e.HighScore {
		e.HighScore = e.Score
	}
}

func (e *Engine) addScore(delta int) {
	e.Score += delta
	if e.Score > e.HighScore {
		e.HighScore = e.Score
	}
}

func (e *Engine) setFeedback(msg string, kind FeedbackKind, ttlMs int) {
	e.FeedbackText = msg
	e.FeedbackKind = kind
	e.FeedbackTTLMs = ttlMs
}

// ClearFeedback clears the transient status message.
func (e *Engine) ClearFeedback() {
	e.FeedbackText = ""
	e.FeedbackKind = FeedbackNone
	e.FeedbackTTLMs = 0
}

// TogglePause switches between ScreenPlaying and ScreenPaused.
func (e *Engine) TogglePause() {
	switch e.Screen {
	case ScreenPlaying:
		e.Screen = ScreenPaused
	case ScreenPaused:
		e.Screen = ScreenPlaying
	}
}

// ToggleCodonChart toggles the reference chart (pauses countdown while open).
func (e *Engine) ToggleCodonChart() {
	if e.Screen == ScreenPlaying || e.Screen == ScreenPaused {
		e.ShowCodonChart = !e.ShowCodonChart
	}
}

// populateChoices fills e.Choices with the correct amino acid and 3 unique distractors
// in O(1) time and O(1) space.
func (e *Engine) populateChoices(target bio.CodonEntry) {
	all := bio.AllAminoAcids()
	correct := bio.AminoAcidInfo{
		Code3:  target.Code3,
		Code1:  target.Code1,
		Name:   target.Name,
		IsStop: target.IsStop,
	}

	e.Choices[0] = correct
	picked := 1
	for picked < 4 {
		cand := all[e.rng.Intn(len(all))]
		if cand.Code3 == correct.Code3 {
			continue
		}
		dup := false
		for j := 1; j < picked; j++ {
			if e.Choices[j].Code3 == cand.Code3 {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		e.Choices[picked] = cand
		picked++
	}

	// Fisher-Yates shuffle on fixed 4-element array.
	e.CorrectChoiceIdx = 0
	for i := 3; i > 0; i-- {
		j := e.rng.Intn(i + 1)
		e.Choices[i], e.Choices[j] = e.Choices[j], e.Choices[i]
		if e.CorrectChoiceIdx == i {
			e.CorrectChoiceIdx = j
		} else if e.CorrectChoiceIdx == j {
			e.CorrectChoiceIdx = i
		}
	}
}

func (e *Engine) pushPeptide(entry bio.CodonEntry) {
	if e.PeptideCount < MaxPeptideTail {
		e.PeptideTail[e.PeptideCount] = entry
		e.PeptideCount++
		return
	}
	copy(e.PeptideTail[:MaxPeptideTail-1], e.PeptideTail[1:])
	e.PeptideTail[MaxPeptideTail-1] = entry
}

// VisibleWindow fills a fixed 5-slot conveyor array (1 past, 1 active, 3 upcoming)
// with zero heap allocations.
func (e *Engine) VisibleWindow() [WindowSlots]CodonSlot {
	var slots [WindowSlots]CodonSlot
	total := e.Gene.CodonCount()
	startCodon := e.CodonIdx - 1

	for i := 0; i < WindowSlots; i++ {
		cIdx := startCodon + i
		if cIdx < 0 || cIdx >= total {
			continue
		}
		slot := CodonSlot{
			Present:       true,
			CodonIdx:      cIdx,
			IsActive:      cIdx == e.CodonIdx,
			IsPast:        cIdx < e.CodonIdx,
			IsHighlighted: e.Gene.IsHighlighted(cIdx),
		}
		baseOff := cIdx * 3
		slot.DNA[0] = e.Gene.DNATemplate[baseOff]
		slot.DNA[1] = e.Gene.DNATemplate[baseOff+1]
		slot.DNA[2] = e.Gene.DNATemplate[baseOff+2]

		b0, _ := bio.TranscribeBase(slot.DNA[0])
		b1, _ := bio.TranscribeBase(slot.DNA[1])
		b2, _ := bio.TranscribeBase(slot.DNA[2])
		slot.Entry, _ = bio.LookupCodonBytes(b0, b1, b2)

		if slot.IsPast {
			slot.MRNA = [3]byte{b0, b1, b2}
			slot.MRNAFilled = 3
		} else if slot.IsActive {
			slot.MRNA = e.CurrentMRNA
			slot.MRNAFilled = e.BasePos
		}
		slots[i] = slot
	}
	return slots
}

// ExpertText returns the current typed answer in Expert Mode.
func (e *Engine) ExpertText() string {
	return string(e.ExpertBuf[:e.ExpertLen])
}
