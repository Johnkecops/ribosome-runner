package bio

import "testing"

func TestTranscribeBase(t *testing.T) {
	cases := []struct {
		in   byte
		want byte
		ok   bool
	}{
		{'A', 'U', true},
		{'T', 'A', true},
		{'C', 'G', true},
		{'G', 'C', true},
		{'a', 'U', true},
		{'t', 'A', true},
		{'c', 'G', true},
		{'g', 'C', true},
		{'U', 0, false},
		{'X', 0, false},
	}
	for _, tc := range cases {
		got, ok := TranscribeBase(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("TranscribeBase(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestReverseTranscribeRoundTrip(t *testing.T) {
	dnaBases := []byte{'A', 'T', 'C', 'G'}
	for _, dna := range dnaBases {
		rna, ok := TranscribeBase(dna)
		if !ok {
			t.Fatalf("TranscribeBase(%q) failed", dna)
		}
		back, ok := ReverseTranscribeBase(rna)
		if !ok || back != dna {
			t.Errorf("round-trip failed: %q -> %q -> %q (ok=%v)", dna, rna, back, ok)
		}
	}
}

func TestAll64CodonsCompleteAndAccurate(t *testing.T) {
	expectedCounts := map[string]int{
		"Phe": 2, "Leu": 6, "Ile": 3, "Met": 1, "Val": 4,
		"Ser": 6, "Pro": 4, "Thr": 4, "Ala": 4, "Tyr": 2,
		"STOP": 3, "His": 2, "Gln": 2, "Asn": 2, "Lys": 2,
		"Asp": 2, "Glu": 2, "Cys": 2, "Trp": 1, "Arg": 6, "Gly": 4,
	}

	bases := []byte{'A', 'U', 'C', 'G'}
	counts := make(map[string]int)
	seen := make(map[string]bool)

	for _, b0 := range bases {
		for _, b1 := range bases {
			for _, b2 := range bases {
				codon := string([]byte{b0, b1, b2})
				entry, ok := LookupCodon(codon)
				if !ok {
					t.Fatalf("LookupCodon(%q) returned false", codon)
				}
				if entry.Codon != codon {
					t.Errorf("index mismatch: queried %q, got entry %q", codon, entry.Codon)
				}
				if seen[codon] {
					t.Errorf("duplicate codon %q", codon)
				}
				seen[codon] = true
				counts[entry.Code3]++
			}
		}
	}

	if len(seen) != 64 {
		t.Fatalf("seen %d codons, want 64", len(seen))
	}

	for aa, want := range expectedCounts {
		if counts[aa] != want {
			t.Errorf("codon count for %s = %d, want %d", aa, counts[aa], want)
		}
	}

	// Spot-check key biological landmarks.
	landmarks := map[string]string{
		"AUG": "Met",
		"UGG": "Trp",
		"UAA": "STOP",
		"UAG": "STOP",
		"UGA": "STOP",
		"UUU": "Phe",
		"GGG": "Gly",
		"AAA": "Lys",
		"CCC": "Pro",
	}
	for c, want := range landmarks {
		entry, ok := LookupCodon(c)
		if !ok || entry.Code3 != want {
			t.Errorf("LookupCodon(%q) = %q (ok=%v), want %q", c, entry.Code3, ok, want)
		}
	}
}

func TestMatchAminoAcidInput(t *testing.T) {
	met, _ := LookupCodon("AUG")
	stop, _ := LookupCodon("UAA")

	if !MatchAminoAcidInput("met", met) || !MatchAminoAcidInput("M", met) || !MatchAminoAcidInput("Methionine", met) {
		t.Errorf("expected Met inputs to match")
	}
	if MatchAminoAcidInput("Leu", met) {
		t.Errorf("expected Leu not to match Met")
	}
	if !MatchAminoAcidInput("stop", stop) || !MatchAminoAcidInput("*", stop) || !MatchAminoAcidInput("ter", stop) {
		t.Errorf("expected STOP inputs to match")
	}
}

func BenchmarkLookupCodonBytes(b *testing.B) {
	var sink CodonEntry
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink, _ = LookupCodonBytes('A', 'U', 'G')
	}
	_ = sink
}
