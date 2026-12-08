package engine

import (
	"testing"

	"ribosome-runner/internal/bio"
)

func TestStandardModeFullLevelClear(t *testing.T) {
	eng := New(Config{
		Mode:            ModeStandard,
		StartLevel:      1,
		SpeedMultiplier: 1.0,
		Seed:            99,
		SkipMenu:        true,
	})

	if eng.Screen != ScreenPlaying {
		t.Fatalf("expected ScreenPlaying, got %v", eng.Screen)
	}

	codons := eng.Gene.CodonCount()
	for c := 0; c < codons; c++ {
		if eng.Phase != PhaseTranscribe {
			t.Fatalf("codon %d: expected PhaseTranscribe", c)
		}
		for b := 0; b < 3; b++ {
			dna := eng.ActiveDNABase()
			rna, ok := bio.TranscribeBase(dna)
			if !ok {
				t.Fatalf("invalid dna base %q", dna)
			}
			eng.InputBase(rna)
		}
		if eng.Phase != PhaseTranslate {
			t.Fatalf("codon %d: expected PhaseTranslate after 3 bases", c)
		}
		// Verify exactly 1 choice matches the target amino acid.
		entry, _ := eng.ActiveCodonEntry()
		if eng.Choices[eng.CorrectChoiceIdx].Code3 != entry.Code3 {
			t.Fatalf("codon %d: choice mismatch: got %s, want %s",
				c, eng.Choices[eng.CorrectChoiceIdx].Code3, entry.Code3)
		}
		eng.InputChoice(eng.CorrectChoiceIdx)
	}

	if eng.Screen != ScreenLevelClear {
		t.Fatalf("expected ScreenLevelClear after finishing level 1, got %v", eng.Screen)
	}
	if eng.Integrity != MaxIntegrity {
		t.Errorf("expected full integrity %d, got %d", MaxIntegrity, eng.Integrity)
	}
	if eng.AccuracyPercent() != 100.0 {
		t.Errorf("expected 100%% accuracy, got %.2f%%", eng.AccuracyPercent())
	}
	if eng.Score <= 0 {
		t.Errorf("expected positive score, got %d", eng.Score)
	}
}

func TestSprintModeSkipsTranslation(t *testing.T) {
	eng := New(Config{
		Mode:       ModeSprint,
		StartLevel: 1,
		Seed:       7,
		SkipMenu:   true,
	})

	// Level 1 has 15 bases (5 codons).
	for i := 0; i < len(eng.Gene.DNATemplate); i++ {
		rna, _ := bio.TranscribeBase(eng.Gene.DNATemplate[i])
		eng.InputBase(rna)
	}

	if eng.Screen != ScreenLevelClear {
		t.Fatalf("expected ScreenLevelClear in sprint mode, got %v", eng.Screen)
	}
	if eng.CodonsTranslated != 5 {
		t.Errorf("expected 5 codons translated, got %d", eng.CodonsTranslated)
	}
}

func TestExpertModeTypingAndErrorPenalty(t *testing.T) {
	eng := New(Config{
		Mode:       ModeExpert,
		StartLevel: 1,
		Seed:       1,
		SkipMenu:   true,
	})

	// Transcribe TAC -> AUG (Met).
	eng.InputBase('A')
	eng.InputBase('U')
	eng.InputBase('G')

	if eng.Phase != PhaseTranslate {
		t.Fatalf("expected PhaseTranslate")
	}

	// Wrong answer costs 1 integrity.
	for _, ch := range []byte("GLY") {
		eng.InputExpertRune(ch)
	}
	eng.SubmitExpert()
	if eng.Integrity != MaxIntegrity-1 {
		t.Fatalf("expected integrity %d after wrong expert answer, got %d", MaxIntegrity-1, eng.Integrity)
	}
	if eng.CodonIdx != 0 {
		t.Fatalf("expected to stay on codon 0 after wrong answer, got %d", eng.CodonIdx)
	}

	// Correct answer ("MET") advances codon.
	for _, ch := range []byte("met") {
		eng.InputExpertRune(ch)
	}
	eng.SubmitExpert()
	if eng.CodonIdx != 1 {
		t.Fatalf("expected codon 1 after correct expert answer, got %d", eng.CodonIdx)
	}
}

func TestTimeoutAndGameOver(t *testing.T) {
	eng := New(Config{
		Mode:       ModeStandard,
		StartLevel: 2, // 11 codons > 5 lives
		Seed:       12,
		SkipMenu:   true,
	})

	for i := 0; i < MaxIntegrity; i++ {
		eng.Tick(eng.CodonTimeMs + 10)
	}
	if eng.Screen != ScreenGameOver {
		t.Fatalf("expected ScreenGameOver after %d timeouts, got %v", MaxIntegrity, eng.Screen)
	}
	if eng.Integrity != 0 {
		t.Fatalf("expected 0 integrity, got %d", eng.Integrity)
	}
}

func TestCodonChartPausesCountdown(t *testing.T) {
	eng := New(Config{
		Mode:       ModeStandard,
		StartLevel: 1,
		Seed:       3,
		SkipMenu:   true,
	})
	before := eng.RemainingMs
	eng.ToggleCodonChart()
	eng.Tick(5000)
	if eng.RemainingMs != before {
		t.Errorf("expected timer paused while chart open: before=%d after=%d", before, eng.RemainingMs)
	}
}

func BenchmarkTickZeroAlloc(b *testing.B) {
	eng := New(Config{
		Mode:       ModeStandard,
		StartLevel: 1,
		Seed:       42,
		SkipMenu:   true,
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eng.RemainingMs = eng.CodonTimeMs
		eng.Tick(50)
	}
}

func BenchmarkVisibleWindowZeroAlloc(b *testing.B) {
	eng := New(Config{
		Mode:       ModeStandard,
		StartLevel: 3,
		Seed:       42,
		SkipMenu:   true,
	})
	var sink [WindowSlots]CodonSlot
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sink = eng.VisibleWindow()
	}
	_ = sink
}
