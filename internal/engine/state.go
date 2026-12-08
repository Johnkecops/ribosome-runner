package engine

import "ribosome-runner/internal/bio"

// ScreenState represents the high-level UI/game state.
type ScreenState int

const (
	ScreenMenu ScreenState = iota
	ScreenPlaying
	ScreenPaused
	ScreenLevelClear
	ScreenVictory
	ScreenGameOver
)

// GameMode selects how the player interacts with each codon.
type GameMode int

const (
	ModeStandard GameMode = iota // Transcribe 3 bases + 4-choice amino acid selection.
	ModeSprint                   // Fast DNA-to-mRNA transcription only.
	ModeExpert                   // Transcribe 3 bases + type amino acid 3-letter/1-letter code.
)

func (m GameMode) String() string {
	switch m {
	case ModeStandard:
		return "Central Dogma (Standard)"
	case ModeSprint:
		return "Transcription Sprint (Easy)"
	case ModeExpert:
		return "Ribosome Expert (Hard)"
	default:
		return "Unknown"
	}
}

// ParseMode parses a CLI mode flag string into a GameMode.
func ParseMode(s string) (GameMode, bool) {
	switch s {
	case "standard", "std", "normal", "":
		return ModeStandard, true
	case "sprint", "easy", "transcribe":
		return ModeSprint, true
	case "expert", "hard", "type":
		return ModeExpert, true
	default:
		return ModeStandard, false
	}
}

// StepPhase tracks whether the player is currently transcribing or translating.
type StepPhase int

const (
	PhaseTranscribe StepPhase = iota
	PhaseTranslate
)

// FeedbackKind classifies transient player feedback banners.
type FeedbackKind int

const (
	FeedbackNone FeedbackKind = iota
	FeedbackSuccess
	FeedbackError
	FeedbackInfo
)

const (
	MaxIntegrity   = 5
	WindowSlots    = 5  // 1 previous codon + 1 active codon + 3 upcoming codons.
	MaxPeptideTail = 14 // Fixed O(1) ring/tail size for rendered polypeptide chain.
)

// CodonSlot represents one visible codon in the fixed-size conveyor window.
type CodonSlot struct {
	Present       bool
	CodonIdx      int
	DNA           [3]byte
	MRNA          [3]byte
	MRNAFilled    int // 0..3
	IsActive      bool
	IsPast        bool
	IsHighlighted bool
	Entry         bio.CodonEntry
}

// Config configures a new Engine instance.
type Config struct {
	Mode            GameMode
	StartLevel      int     // 1..4 for curated levels, 0 or 5 for Endless mode.
	Endless         bool    // True to launch directly into Endless ORF waves.
	SpeedMultiplier float64 // Default 1.0.
	Seed            int64   // Deterministic RNG seed.
	SkipMenu        bool    // Start directly in ScreenPlaying when CLI flags request it.
}
