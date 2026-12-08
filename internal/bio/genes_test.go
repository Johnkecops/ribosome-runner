package bio

import (
	"math/rand"
	"strings"
	"testing"
)

func TestBuiltinLevelsAreValidORFs(t *testing.T) {
	levels := BuiltinLevels()
	if len(levels) != 4 {
		t.Fatalf("expected 4 builtin levels, got %d", len(levels))
	}

	expectedPeptides := []string{
		"MGAK*",
		"MCYIQNCPLG*",
		"MFVNQHLCGSHLVE*",
		"MPVPWPTLVTTFSYGVQCF*",
	}

	for i, lvl := range levels {
		if !ValidateORF(lvl.DNATemplate) {
			t.Errorf("level %d (%s) failed ValidateORF: %s", lvl.ID, lvl.Name, lvl.DNATemplate)
		}
		var sb strings.Builder
		for c := 0; c < lvl.CodonCount(); c++ {
			b0, _ := TranscribeBase(lvl.DNATemplate[c*3])
			b1, _ := TranscribeBase(lvl.DNATemplate[c*3+1])
			b2, _ := TranscribeBase(lvl.DNATemplate[c*3+2])
			entry, ok := LookupCodonBytes(b0, b1, b2)
			if !ok {
				t.Fatalf("level %d codon %d invalid", lvl.ID, c)
			}
			sb.WriteByte(entry.Code1)
		}
		if sb.String() != expectedPeptides[i] {
			t.Errorf("level %d (%s) peptide = %q, want %q", lvl.ID, lvl.Name, sb.String(), expectedPeptides[i])
		}
	}

	// Verify GFP chromophore highlight codons are Ser-Tyr-Gly.
	gfp := levels[3]
	wantChrom := "SYG"
	var gotChrom strings.Builder
	for _, idx := range gfp.HighlightCodons {
		b0, _ := TranscribeBase(gfp.DNATemplate[idx*3])
		b1, _ := TranscribeBase(gfp.DNATemplate[idx*3+1])
		b2, _ := TranscribeBase(gfp.DNATemplate[idx*3+2])
		entry, _ := LookupCodonBytes(b0, b1, b2)
		gotChrom.WriteByte(entry.Code1)
	}
	if gotChrom.String() != wantChrom {
		t.Errorf("GFP highlight motif = %q, want %q", gotChrom.String(), wantChrom)
	}
}

func TestGenerateORFReproducibleAndValid(t *testing.T) {
	rng1 := rand.New(rand.NewSource(42))
	rng2 := rand.New(rand.NewSource(42))

	for wave := 1; wave <= 10; wave++ {
		g1 := GenerateORF(rng1, 8+wave, wave)
		g2 := GenerateORF(rng2, 8+wave, wave)
		if g1.DNATemplate != g2.DNATemplate {
			t.Fatalf("wave %d not deterministic for identical seeds", wave)
		}
		if !ValidateORF(g1.DNATemplate) {
			t.Errorf("wave %d produced invalid ORF: %s", wave, g1.DNATemplate)
		}
		if g1.CodonCount() != 8+wave+2 {
			t.Errorf("wave %d codon count = %d, want %d", wave, g1.CodonCount(), 8+wave+2)
		}
	}
}
