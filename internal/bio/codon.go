package bio

import "strings"

// CodonEntry describes one entry in the 64-codon standard genetic code table.
type CodonEntry struct {
	Codon   string
	Code3   string
	Code1   byte
	Name    string
	IsStart bool
	IsStop  bool
}

// AminoAcidInfo represents one distinct translation target (20 amino acids + STOP).
type AminoAcidInfo struct {
	Code3  string
	Code1  byte
	Name   string
	IsStop bool
}

// RNABaseIndex maps an mRNA nucleotide (A, U, C, G) to a 2-bit index (0..3).
// Returns (-1, false) for invalid bases.
func RNABaseIndex(b byte) (int, bool) {
	switch b {
	case 'A', 'a':
		return 0, true
	case 'U', 'u':
		return 1, true
	case 'C', 'c':
		return 2, true
	case 'G', 'g':
		return 3, true
	default:
		return -1, false
	}
}

// TranscribeBase converts a DNA template base (3'->5') to its complementary
// mRNA base (5'->3'): A->U, T->A, C->G, G->C.
func TranscribeBase(dna byte) (byte, bool) {
	switch dna {
	case 'A', 'a':
		return 'U', true
	case 'T', 't':
		return 'A', true
	case 'C', 'c':
		return 'G', true
	case 'G', 'g':
		return 'C', true
	default:
		return 0, false
	}
}

// ReverseTranscribeBase converts an mRNA base (5'->3') back to its DNA
// template complement (3'->5'): U->A, A->T, G->C, C->G.
func ReverseTranscribeBase(rna byte) (byte, bool) {
	switch rna {
	case 'U', 'u':
		return 'A', true
	case 'A', 'a':
		return 'T', true
	case 'G', 'g':
		return 'C', true
	case 'C', 'c':
		return 'G', true
	default:
		return 0, false
	}
}

// codonTable holds the complete 64-codon standard genetic code indexed by
// 16*idx(b0) + 4*idx(b1) + idx(b2) where A=0, U=1, C=2, G=3.
// This guarantees O(1) lookup time and O(1) auxiliary space.
var codonTable = [64]CodonEntry{
	// 0..15: A**
	0:  {Codon: "AAA", Code3: "Lys", Code1: 'K', Name: "Lysine"},
	1:  {Codon: "AAU", Code3: "Asn", Code1: 'N', Name: "Asparagine"},
	2:  {Codon: "AAC", Code3: "Asn", Code1: 'N', Name: "Asparagine"},
	3:  {Codon: "AAG", Code3: "Lys", Code1: 'K', Name: "Lysine"},
	4:  {Codon: "AUA", Code3: "Ile", Code1: 'I', Name: "Isoleucine"},
	5:  {Codon: "AUU", Code3: "Ile", Code1: 'I', Name: "Isoleucine"},
	6:  {Codon: "AUC", Code3: "Ile", Code1: 'I', Name: "Isoleucine"},
	7:  {Codon: "AUG", Code3: "Met", Code1: 'M', Name: "Methionine", IsStart: true},
	8:  {Codon: "ACA", Code3: "Thr", Code1: 'T', Name: "Threonine"},
	9:  {Codon: "ACU", Code3: "Thr", Code1: 'T', Name: "Threonine"},
	10: {Codon: "ACC", Code3: "Thr", Code1: 'T', Name: "Threonine"},
	11: {Codon: "ACG", Code3: "Thr", Code1: 'T', Name: "Threonine"},
	12: {Codon: "AGA", Code3: "Arg", Code1: 'R', Name: "Arginine"},
	13: {Codon: "AGU", Code3: "Ser", Code1: 'S', Name: "Serine"},
	14: {Codon: "AGC", Code3: "Ser", Code1: 'S', Name: "Serine"},
	15: {Codon: "AGG", Code3: "Arg", Code1: 'R', Name: "Arginine"},

	// 16..31: U**
	16: {Codon: "UAA", Code3: "STOP", Code1: '*', Name: "Stop (Ochre)", IsStop: true},
	17: {Codon: "UAU", Code3: "Tyr", Code1: 'Y', Name: "Tyrosine"},
	18: {Codon: "UAC", Code3: "Tyr", Code1: 'Y', Name: "Tyrosine"},
	19: {Codon: "UAG", Code3: "STOP", Code1: '*', Name: "Stop (Amber)", IsStop: true},
	20: {Codon: "UUA", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	21: {Codon: "UUU", Code3: "Phe", Code1: 'F', Name: "Phenylalanine"},
	22: {Codon: "UUC", Code3: "Phe", Code1: 'F', Name: "Phenylalanine"},
	23: {Codon: "UUG", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	24: {Codon: "UCA", Code3: "Ser", Code1: 'S', Name: "Serine"},
	25: {Codon: "UCU", Code3: "Ser", Code1: 'S', Name: "Serine"},
	26: {Codon: "UCC", Code3: "Ser", Code1: 'S', Name: "Serine"},
	27: {Codon: "UCG", Code3: "Ser", Code1: 'S', Name: "Serine"},
	28: {Codon: "UGA", Code3: "STOP", Code1: '*', Name: "Stop (Opal)", IsStop: true},
	29: {Codon: "UGU", Code3: "Cys", Code1: 'C', Name: "Cysteine"},
	30: {Codon: "UGC", Code3: "Cys", Code1: 'C', Name: "Cysteine"},
	31: {Codon: "UGG", Code3: "Trp", Code1: 'W', Name: "Tryptophan"},

	// 32..47: C**
	32: {Codon: "CAA", Code3: "Gln", Code1: 'Q', Name: "Glutamine"},
	33: {Codon: "CAU", Code3: "His", Code1: 'H', Name: "Histidine"},
	34: {Codon: "CAC", Code3: "His", Code1: 'H', Name: "Histidine"},
	35: {Codon: "CAG", Code3: "Gln", Code1: 'Q', Name: "Glutamine"},
	36: {Codon: "CUA", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	37: {Codon: "CUU", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	38: {Codon: "CUC", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	39: {Codon: "CUG", Code3: "Leu", Code1: 'L', Name: "Leucine"},
	40: {Codon: "CCA", Code3: "Pro", Code1: 'P', Name: "Proline"},
	41: {Codon: "CCU", Code3: "Pro", Code1: 'P', Name: "Proline"},
	42: {Codon: "CCC", Code3: "Pro", Code1: 'P', Name: "Proline"},
	43: {Codon: "CCG", Code3: "Pro", Code1: 'P', Name: "Proline"},
	44: {Codon: "CGA", Code3: "Arg", Code1: 'R', Name: "Arginine"},
	45: {Codon: "CGU", Code3: "Arg", Code1: 'R', Name: "Arginine"},
	46: {Codon: "CGC", Code3: "Arg", Code1: 'R', Name: "Arginine"},
	47: {Codon: "CGG", Code3: "Arg", Code1: 'R', Name: "Arginine"},

	// 48..63: G**
	48: {Codon: "GAA", Code3: "Glu", Code1: 'E', Name: "Glutamic acid"},
	49: {Codon: "GAU", Code3: "Asp", Code1: 'D', Name: "Aspartic acid"},
	50: {Codon: "GAC", Code3: "Asp", Code1: 'D', Name: "Aspartic acid"},
	51: {Codon: "GAG", Code3: "Glu", Code1: 'E', Name: "Glutamic acid"},
	52: {Codon: "GUA", Code3: "Val", Code1: 'V', Name: "Valine"},
	53: {Codon: "GUU", Code3: "Val", Code1: 'V', Name: "Valine"},
	54: {Codon: "GUC", Code3: "Val", Code1: 'V', Name: "Valine"},
	55: {Codon: "GUG", Code3: "Val", Code1: 'V', Name: "Valine"},
	56: {Codon: "GCA", Code3: "Ala", Code1: 'A', Name: "Alanine"},
	57: {Codon: "GCU", Code3: "Ala", Code1: 'A', Name: "Alanine"},
	58: {Codon: "GCC", Code3: "Ala", Code1: 'A', Name: "Alanine"},
	59: {Codon: "GCG", Code3: "Ala", Code1: 'A', Name: "Alanine"},
	60: {Codon: "GGA", Code3: "Gly", Code1: 'G', Name: "Glycine"},
	61: {Codon: "GGU", Code3: "Gly", Code1: 'G', Name: "Glycine"},
	62: {Codon: "GGC", Code3: "Gly", Code1: 'G', Name: "Glycine"},
	63: {Codon: "GGG", Code3: "Gly", Code1: 'G', Name: "Glycine"},
}

// allAminoAcids stores the 20 standard amino acids plus STOP in fixed O(1) space.
var allAminoAcids = [21]AminoAcidInfo{
	{Code3: "Ala", Code1: 'A', Name: "Alanine"},
	{Code3: "Arg", Code1: 'R', Name: "Arginine"},
	{Code3: "Asn", Code1: 'N', Name: "Asparagine"},
	{Code3: "Asp", Code1: 'D', Name: "Aspartic acid"},
	{Code3: "Cys", Code1: 'C', Name: "Cysteine"},
	{Code3: "Gln", Code1: 'Q', Name: "Glutamine"},
	{Code3: "Glu", Code1: 'E', Name: "Glutamic acid"},
	{Code3: "Gly", Code1: 'G', Name: "Glycine"},
	{Code3: "His", Code1: 'H', Name: "Histidine"},
	{Code3: "Ile", Code1: 'I', Name: "Isoleucine"},
	{Code3: "Leu", Code1: 'L', Name: "Leucine"},
	{Code3: "Lys", Code1: 'K', Name: "Lysine"},
	{Code3: "Met", Code1: 'M', Name: "Methionine"},
	{Code3: "Phe", Code1: 'F', Name: "Phenylalanine"},
	{Code3: "Pro", Code1: 'P', Name: "Proline"},
	{Code3: "Ser", Code1: 'S', Name: "Serine"},
	{Code3: "Thr", Code1: 'T', Name: "Threonine"},
	{Code3: "Trp", Code1: 'W', Name: "Tryptophan"},
	{Code3: "Tyr", Code1: 'Y', Name: "Tyrosine"},
	{Code3: "Val", Code1: 'V', Name: "Valine"},
	{Code3: "STOP", Code1: '*', Name: "Stop Codon", IsStop: true},
}

// LookupCodonBytes resolves 3 mRNA bases into a CodonEntry in O(1) time and zero allocations.
func LookupCodonBytes(b0, b1, b2 byte) (CodonEntry, bool) {
	i0, ok0 := RNABaseIndex(b0)
	i1, ok1 := RNABaseIndex(b1)
	i2, ok2 := RNABaseIndex(b2)
	if !ok0 || !ok1 || !ok2 {
		return CodonEntry{}, false
	}
	return codonTable[16*i0+4*i1+i2], true
}

// LookupCodon resolves a 3-character mRNA codon string in O(1) time.
func LookupCodon(codon string) (CodonEntry, bool) {
	if len(codon) != 3 {
		return CodonEntry{}, false
	}
	return LookupCodonBytes(codon[0], codon[1], codon[2])
}

// CodonTable returns a pointer to the fixed 64-entry genetic code array.
func CodonTable() *[64]CodonEntry {
	return &codonTable
}

// AllAminoAcids returns a pointer to the fixed 21-entry amino acid array.
func AllAminoAcids() *[21]AminoAcidInfo {
	return &allAminoAcids
}

// MatchAminoAcidInput checks whether user text in Expert Mode matches the expected CodonEntry.
// Accepts 3-letter code (e.g. "MET", "STOP"), 1-letter code (e.g. "M", "*"), or full name.
func MatchAminoAcidInput(input string, target CodonEntry) bool {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return false
	}
	if strings.EqualFold(trimmed, target.Code3) {
		return true
	}
	if len(trimmed) == 1 && strings.EqualFold(trimmed, string(target.Code1)) {
		return true
	}
	if target.IsStop && strings.EqualFold(trimmed, "TER") {
		return true
	}
	return strings.EqualFold(trimmed, target.Name)
}
