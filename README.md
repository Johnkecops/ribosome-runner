# Ribosome Runner

Ribosome Runner is a terminal arcade game written in Go (using Bubble Tea and Lip Gloss) for practicing the Central Dogma of molecular biology. You transcribe a moving DNA template strand (`3' -> 5'`) into messenger RNA (`5' -> 3'`) and translate each 3-base mRNA codon into its corresponding amino acid using the full 64-codon standard genetic code. The program compiles into a single native binary and runs in `O(1)` time per step with `O(1)` auxiliary memory.

## Biological context

### From DNA to protein

Cells build proteins from DNA instructions in two linked stages: transcription and translation. Ribosome Runner turns both stages into an interactive loop.

During **transcription**, RNA polymerase reads the template (antisense) strand of DNA in the `3' -> 5'` direction and builds a complementary mRNA strand in the `5' -> 3'` direction. RNA uses uracil (`U`) where DNA uses thymine (`T`), so Watson-Crick base pairing follows four rules:

| DNA template (`3' -> 5'`) | Complementary mRNA (`5' -> 3'`) |
| :---: | :---: |
| `A` (Adenine) | `U` (Uracil) |
| `T` (Thymine) | `A` (Adenine) |
| `C` (Cytosine) | `G` (Guanine) |
| `G` (Guanine) | `C` (Cytosine) |

During **translation**, the ribosome moves along the mRNA strand three bases at a time. Each non-overlapping triplet is a **codon**. Because four RNA bases can occupy three positions, the standard genetic code contains `4^3 = 64` codons: `61` sense codons that specify the `20` standard amino acids, and `3` stop codons that end protein synthesis.

The genetic code is degenerate (redundant), meaning most amino acids are encoded by more than one codon. Leucine, Serine, and Arginine each have six codons, whereas Methionine (`AUG`) and Tryptophan (`UGG`) have only one. Degeneracy buffers organisms against many point mutations, especially in the third ("wobble") codon position.

### Open reading frames, start codons, and stop codons

Every level in the game is a valid open reading frame (ORF):

- **Initiation:** Each DNA template begins with `TAC`, which transcribes to `AUG`. In translation, `AUG` acts as the start codon and places Methionine (`Met`) at the N-terminus of the growing polypeptide.
- **Elongation:** All internal triplets are sense codons. No premature stop codons appear inside the coding body.
- **Termination:** Each template ends with `ATT`, `ATC`, or `ACT`, which transcribe to `UAA` (Ochre), `UAG` (Amber), or `UGA` (Opal). Stop codons do not recruit an aminoacyl-tRNA; instead, release factors bind the ribosome and free the finished polypeptide chain.

### Gameplay penalties as molecular events

Mistakes during play correspond directly to errors in gene expression:

- Entering the wrong mRNA nucleotide triggers a **mismatch** warning, analogous to a nucleotide misincorporation during transcription.
- Choosing the wrong amino acid triggers a **missense** warning, analogous to substituting an unintended amino acid into the peptide chain.
- Letting the codon timer expire triggers a **ribosome stall**, reducing Cell Integrity by one before the ribosome advances to the next triplet.

### Curated biological mini-genes

Campaign mode progresses through four curated sequences before opening Endless ORF mode:

1. **Level 1: Tutorial Peptide (`5` codons, `15` bases)**
   Template `TACCCACGATTCATT` encodes `Met-Gly-Ala-Lys-STOP`. This short synthetic ORF introduces base pairing, start/stop framing, and translation selection at a slow base timer (`11.0 s` per codon at `1.0x` speed).
2. **Level 2: Oxytocin Nonapeptide (`11` codons, `33` bases)**
   Encodes initiating `Met`, the nine-residue mature mammalian neuropeptide hormone oxytocin (`Cys-Tyr-Ile-Gln-Asn-Cys-Pro-Leu-Gly`, or `CYIQNCPLG`), and a `UAG` stop codon. In vivo, oxytocin is cleaved from a longer preprohormone precursor and stabilized by an intramolecular disulfide bridge between `Cys1` and `Cys6`.
3. **Level 3: Human Insulin B-Chain Motif (`15` codons, `45` bases)**
   Encodes initiating `Met`, the first 13 residues of the human insulin B-chain (`Phe-Val-Asn-Gln-His-Leu-Cys-Gly-Ser-His-Leu-Val-Glu`, positions B1 to B13), and a `UGA` stop codon. In mature human insulin, the cysteine at position B7 forms an interchain disulfide bond with the insulin A-chain.
4. **Level 4: *Aequorea victoria* GFP Chromophore Region (`20` codons, `60` bases)**
   Encodes initiating `Met`, residues 54 to 71 of wild-type jellyfish Green Fluorescent Protein (`P-V-P-W-P-T-L-V-T-T-F-S-Y-G-V-Q-C-F`), and a `UAA` stop codon. Codons 13, 14, and 15 (`Ser65-Tyr66-Gly67`) are flagged with `★MOTIF` on the conveyor because those three residues autocatalytically cyclize and oxidize to form the fluorescent chromophore.
5. **Endless ORF Mode**
   Generates valid synthetic open reading frames using a seeded pseudorandom generator. Wave length increases from `9` total codons on wave 1 up to `27` codons, while the base codon timer tightens from `9.0 s` down to `4.2 s`.

### Biological simplifications

To keep arcade pacing tight, the game intentionally omits several real cellular mechanisms: eukaryotic pre-mRNA splicing (introns and exons), 5' capping and 3' polyadenylation, tRNA aminoacylation, ribosome A/P/E-site translocation kinetics, wobble base-pairing mechanics, and post-translational folding or proteolytic cleavage. Levels 2 through 4 are condensed into standalone mini-ORFs rather than full-length natural transcripts.

## How to play

### Reading the screen

When a level starts, the terminal displays a five-codon sliding conveyor centered on the active ribosome:

```text
+----------------------------------------------------------------------+
| RIBOSOME RUNNER  |  LVL 2: Oxytocin (2/11)  |  SCORE: 130  |  x1 (4) |
| INTEGRITY: ♥♥♥♥♥   SPEED: 1.00x   ACC: 100%   [?] Chart  [P] Pause   |
+----------------------------------------------------------------------+
|   Top row: DNA (3'->5')   |   Bottom row: mRNA (5'->3')              |
|   [ T A C ]   [[ A C G ]]   [ A T G ]   [ T A G ]   [ G T C ]        |
|   [ A U G ]   [[ U ? _ ]]   [ _ _ _ ]   [ _ _ _ ]   [ _ _ _ ]        |
|      Met          #2           #3          #4          #5            |
|                ▲ ACTIVE RIBOSOME                                     |
|   TIME: [████████████████████████░░░░░░░░░░░░] 6.4s                  |
+----------------------------------------------------------------------+
|   PHASE 1: TRANSCRIBE  Transcribe DNA base C (position 2/3)          |
|   Press A, U, C, or G   (A->U, T->A, C->G, G->C)                     |
|                                                                      |
|   Polypeptide: Met                                                   |
+----------------------------------------------------------------------+
```

- **Top bar:** Shows the current gene, codon progress (`current/total`), score, combo multiplier, remaining Cell Integrity hearts, speed multiplier, and input accuracy.
- **Conveyor track:** Displays one completed codon on the left, the active codon in a double-lined box above `▲ ACTIVE RIBOSOME`, and up to three upcoming codons on the right. The top row in each box is the DNA template (`3' -> 5'`), and the bottom row is the mRNA (`5' -> 3'`) you are synthesizing. The `?` cursor marks the exact base expected next.
- **Countdown bar:** Drains continuously while you work on the active codon, shifting from green to yellow below 50% and red below 25%.
- **Polypeptide line:** Tracks the most recent residues assembled into your peptide chain.

### Step-by-step walkthrough of a codon

Take the start codon `TAC` as an example:

1. **Transcribe three DNA bases (Phase 1):**
   Look at the active box above `▲ ACTIVE RIBOSOME`. The DNA bases are `T`, `A`, and `C`.
   - With `?` under `T`, press `A`.
   - With `?` under `A`, press `U`.
   - With `?` under `C`, press `G`.
   Your mRNA box now reads `A U G`.
2. **Translate the mRNA codon (Phase 2):**
   - In **Standard mode**, four amino acid options appear in a 2x2 grid. Press `1`, `2`, `3`, or `4` to pick `Met (Methionine)`.
   - In **Expert mode**, type the 3-letter code (`MET`), the 1-letter code (`M`), or the full name (`Methionine`), then press `Enter`. For stop codons, `STOP`, `*`, and `TER` are all accepted.
   - In **Transcription Sprint mode**, Phase 2 is skipped automatically and the conveyor shifts right away to the next codon.
3. **Finish the gene:**
   Continue until you transcribe and translate the terminal stop codon (`UAA`, `UAG`, or `UGA`). Completing the gene awards an integrity bonus and moves to the level summary screen.

### Using the codon reference chart

You do not need to memorize all 64 codons before playing. Press `?` at any point during gameplay (or `H` outside Expert typing) to open the full 64-codon standard genetic code table. Opening the chart automatically pauses the countdown timer until you close it with `?`, `H`, `Space`, or `Esc`.

### Game modes

| Mode | CLI flag | What you do per codon | Timer scaling |
| :--- | :--- | :--- | :---: |
| Central Dogma (Standard) | `--mode standard` | Transcribe 3 bases (`A/U/C/G`), then pick the amino acid (`1-4`) | `1.00x` base time |
| Transcription Sprint (Easy) | `--mode sprint` | Transcribe DNA to mRNA continuously (`A/U/C/G`), no translation step | `0.65x` base time |
| Ribosome Expert (Hard) | `--mode expert` | Transcribe 3 bases (`A/U/C/G`), then type the 3-letter or 1-letter code | `1.35x` base time |

### Scoring, combos, and Cell Integrity

- **Base transcription:** `+10 x multiplier` points per correct mRNA base.
- **Codon translation:** `+50 x multiplier` points per correct amino acid.
- **Gene completion bonus:** `+200 x remaining Cell Integrity` upon translating the stop codon.
- **Combo multiplier:** Every 5 consecutive correct inputs raises the multiplier by 1, up to a maximum of `5x` (`1x` at streak 0 to 4, `2x` at 5 to 9, `3x` at 10 to 14, `4x` at 15 to 19, `5x` at 20+).
- **Cell Integrity:** Every run begins with `5` hearts. A wrong base, wrong amino acid, or codon timeout deducts `1` heart and resets your combo to `0`. Reaching `0` hearts triggers Game Over.

### Controls

#### Main menu

| Key | Action |
| :--- | :--- |
| `Up` / `Down` or `K` / `J` | Move selection cursor |
| `Left` / `Right` or `H` / `L` | Change game mode, starting gene, or speed (`0.75x` to `2.0x`) |
| `Enter` / `Space` / `S` | Start game (or cycle selected option) |
| `Q` / `Esc` / `Ctrl+C` | Quit |

#### During gameplay

| Key | Action |
| :--- | :--- |
| `A`, `U`, `C`, `G` | Enter complementary mRNA base (Phase 1) |
| `1`, `2`, `3`, `4` | Pick translated amino acid (Phase 2, Standard mode) |
| `A-Z`, `*`, `Backspace`, `Enter` | Type and submit amino acid code (Phase 2, Expert mode) |
| `?` (or `H` outside Expert typing) | Toggle 64-codon reference chart (pauses timer) |
| `P` or `Space` (`Esc` in Expert typing) | Pause or resume |
| `R` | Restart current run |
| `Q` or `Esc` | Return to main menu |
| `Ctrl+C` | Quit immediately |

#### Pause, level clear, and game over screens

| Key | Action |
| :--- | :--- |
| `Enter` / `Space` / `N` | Advance to next gene (Level Clear) or retry (Game Over) |
| `P` / `Space` / `Esc` | Resume gameplay (Pause screen) |
| `R` | Replay / restart run |
| `M` | Return to main menu |
| `Q` / `Ctrl+C` | Quit |

## Build, run, and CLI options

Requires Go 1.21+ (tested on Go `1.27.4` macOS `arm64`) and a terminal at least `66` columns wide by `20` rows tall.

```bash
# Build stripped standalone native binary into bin/ribosome-runner
make build

# Build and launch immediately
make run

# Run static analysis and full race-checked unit tests
make test

# Run O(1) lookup and zero-allocation engine benchmarks
make bench

# Cross-compile binaries for macOS (arm64/amd64), Linux (amd64), and Windows (amd64)
make build-all
```

### Command-line flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--mode` | `standard` | Game mode: `standard`, `sprint`, or `expert` |
| `--level` | `1` | Starting level (`1` to `4` for curated genes, `5` for Endless) |
| `--endless` | `false` | Launch directly in Endless ORF mode |
| `--speed` | `1.0` | Speed multiplier (clamped to `0.5` through `3.0`) |
| `--seed` | `0` | RNG seed for deterministic runs (`0` uses current timestamp) |
| `--start` | `false` | Skip the main menu and start playing right away |
| `--no-color` | `false` | Disable ANSI colors (also respects the `NO_COLOR` environment variable) |
| `--version` | `false` | Print version string and exit |

Examples:

```bash
# Launch directly into Level 4 (GFP Chromophore Region) in Standard mode
./bin/ribosome-runner --mode standard --level 4 --start

# Practice rapid transcription at 1.5x speed in Endless mode with a fixed seed
./bin/ribosome-runner --mode sprint --endless --speed 1.5 --seed 42 --start

# Run in monochrome terminal mode
./bin/ribosome-runner --no-color
```

## Algorithmic complexity and architecture

The codebase separates molecular biology (`internal/bio`), deterministic game state (`internal/engine`), and terminal rendering (`internal/ui`) so all game logic can be tested without a TTY.

- **Time complexity:** `O(1)` per keystroke and timer tick, and `O(n)` across a gene of length `n`. Each mRNA base maps to a 2-bit integer (`A=0, U=1, C=2, G=3`), indexing directly into a static `[64]CodonEntry` array via `16*b0 + 4*b1 + b2`.
- **Space complexity:** `O(1)` auxiliary memory. The conveyor window uses a fixed `[5]CodonSlot` array, the polypeptide preview uses a fixed `[14]CodonEntry` ring buffer, and multiple-choice generation fills a fixed `[4]AminoAcidInfo` array in place.
- **Measured hot-path benchmarks (`go test -bench=. -benchmem` on Apple M3):**
  - `BenchmarkLookupCodonBytes`: `6.23 ns/op`, `0 B/op`, `0 allocs/op`
  - `BenchmarkTickZeroAlloc`: `2.77 ns/op`, `0 B/op`, `0 allocs/op`
  - `BenchmarkVisibleWindowZeroAlloc`: `111.5 ns/op`, `0 B/op`, `0 allocs/op`

## Disclaimer

AI Assistance Disclaimer: This codebase was developed with the assistance of Google Antigravity. While the AI provided code generation, debugging, and structural support, the human developer maintains full responsibility for reviewing, testing, and maintaining all content and functionality
