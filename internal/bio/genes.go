package bio

import "math/rand"

// Gene describes a playable DNA template sequence level.
type Gene struct {
	ID              int
	Name            string
	Description     string
	DNATemplate     string // 3'->5' template strand; length is always a multiple of 3.
	BaseCodonTimeMs int    // Allowed time per codon in milliseconds at 1.0x speed.
	HighlightCodons []int  // Optional 0-based codon indices with biological significance.
	HighlightNote   string // Explanation of highlighted motif.
}

// CodonCount returns the number of codons in the gene.
func (g Gene) CodonCount() int {
	return len(g.DNATemplate) / 3
}

// IsHighlighted reports whether codonIdx belongs to a biological motif highlight.
func (g Gene) IsHighlighted(codonIdx int) bool {
	for _, idx := range g.HighlightCodons {
		if idx == codonIdx {
			return true
		}
	}
	return false
}

// BuiltinLevels returns the 4 curated biological mini-gene levels.
func BuiltinLevels() []Gene {
	return []Gene{
		{
			ID:              1,
			Name:            "Tutorial Peptide",
			Description:     "Short 5-codon synthetic gene: Met-Gly-Ala-Lys-STOP.",
			DNATemplate:     "TACCCACGATTCATT",
			BaseCodonTimeMs: 11000,
		},
		{
			ID:              2,
			Name:            "Oxytocin Nonapeptide",
			Description:     "Mammalian neuropeptide hormone motif: Met-Cys-Tyr-Ile-Gln-Asn-Cys-Pro-Leu-Gly-STOP.",
			DNATemplate:     "TACACGATGTAGGTCTTGACGGGGGACCCGATC",
			BaseCodonTimeMs: 9500,
		},
		{
			ID:              3,
			Name:            "Insulin B-Chain Motif",
			Description:     "Human insulin B-chain N-terminal fragment (B1-B13): Met-FVNQHLCGSHLVE-STOP.",
			DNATemplate:     "TACAAGCACTTGGTTGTGGACACGCCGAGTGTGGACCACCTTACT",
			BaseCodonTimeMs: 8500,
		},
		{
			ID:              4,
			Name:            "GFP Chromophore Region",
			Description:     "Aequorea victoria GFP (residues 54-71) containing the Ser65-Tyr66-Gly67 chromophore.",
			DNATemplate:     "TACGGTCAGGGAACCGGTTGGGAACAGTGATGAAAGAGAATACCACAAGTTACGAAAATT",
			BaseCodonTimeMs: 7500,
			HighlightCodons: []int{12, 13, 14},
			HighlightNote:   "Chromophore triad: Ser65-Tyr66-Gly67",
		},
	}
}

// nonStopCodonIndices stores the 61 sense codon indices in codonTable for O(1) random sampling.
var nonStopCodonIndices = buildNonStopIndices()

var stopTemplateTriplets = [3]string{"ATT", "ATC", "ACT"} // mRNA: UAA, UAG, UGA

func buildNonStopIndices() [61]int {
	var indices [61]int
	pos := 0
	for i, entry := range codonTable {
		if !entry.IsStop {
			indices[pos] = i
			pos++
		}
	}
	return indices
}

// GenerateORF generates a valid DNA template open reading frame (3'->5')
// starting with TAC (mRNA AUG), followed by internalCodons non-stop sense codons,
// and ending with a stop codon template (ATT, ATC, or ACT).
func GenerateORF(rng *rand.Rand, internalCodons int, wave int) Gene {
	if internalCodons < 1 {
		internalCodons = 1
	}
	totalCodons := internalCodons + 2
	buf := make([]byte, 0, totalCodons*3)

	// Start codon: DNA TAC -> mRNA AUG (Met)
	buf = append(buf, 'T', 'A', 'C')

	for i := 0; i < internalCodons; i++ {
		idx := nonStopCodonIndices[rng.Intn(len(nonStopCodonIndices))]
		rna := codonTable[idx].Codon
		for j := 0; j < 3; j++ {
			dnaBase, _ := ReverseTranscribeBase(rna[j])
			buf = append(buf, dnaBase)
		}
	}

	stopTriplet := stopTemplateTriplets[rng.Intn(len(stopTemplateTriplets))]
	buf = append(buf, stopTriplet...)

	timeMs := 9000 - (wave-1)*450
	if timeMs < 4200 {
		timeMs = 4200
	}

	return Gene{
		ID:              wave,
		Name:            "Endless ORF",
		Description:     "Procedurally generated open reading frame.",
		DNATemplate:     string(buf),
		BaseCodonTimeMs: timeMs,
	}
}

// ValidateORF checks that a DNA template strand is a valid coding sequence:
// multiple of 3, valid DNA bases only, starts with AUG, ends with STOP, and has no internal stops.
func ValidateORF(dnaTemplate string) bool {
	if len(dnaTemplate) < 6 || len(dnaTemplate)%3 != 0 {
		return false
	}
	codons := len(dnaTemplate) / 3
	for c := 0; c < codons; c++ {
		var rna [3]byte
		for j := 0; j < 3; j++ {
			base, ok := TranscribeBase(dnaTemplate[c*3+j])
			if !ok {
				return false
			}
			rna[j] = base
		}
		entry, ok := LookupCodonBytes(rna[0], rna[1], rna[2])
		if !ok {
			return false
		}
		if c == 0 && !entry.IsStart {
			return false
		}
		if c == codons-1 && !entry.IsStop {
			return false
		}
		if c > 0 && c < codons-1 && entry.IsStop {
			return false
		}
	}
	return true
}
