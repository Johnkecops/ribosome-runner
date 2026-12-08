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

### Prerequisites

- **Go toolchain:** `go.mod` targets Go `1.27.4` (install from [go.dev/dl](https://go.dev/dl/) and check with `go version`).
- **Git:** Required to clone the repository.
- **Terminal size and encoding:** At least `66` columns wide by `20` rows tall with UTF-8 support (macOS Terminal or iTerm2, Linux GNOME Terminal, Alacritty, or Kitty, and Windows Terminal on Windows).
- **Make (optional):** Used only for convenience shortcuts on macOS and Linux. All platforms can build directly with `go build` and `go install`.

### macOS

1. **Install Go (if not installed):**

   ```bash
   brew install go
   ```

   Alternatively, download the macOS `.pkg` installer (Apple Silicon `arm64` or Intel `amd64`) from [go.dev/dl](https://go.dev/dl/).

2. **Clone and build the binary:**

   ```bash
   git clone https://github.com/Johnkecops/ribosome-runner.git
   cd ribosome-runner

   # Using Make
   make build

   # Or directly with Go
   mkdir -p bin
   go build -ldflags="-s -w" -o bin/ribosome-runner ./cmd/ribosome-runner
   ```

3. **Run directly from the build folder:**

   ```bash
   ./bin/ribosome-runner
   ```

4. **Install globally on your `PATH`:**

   Option A installs via Go into `$(go env GOPATH)/bin`:

   ```bash
   go install -ldflags="-s -w" ./cmd/ribosome-runner
   ```

   Make sure `$(go env GOPATH)/bin` is in `~/.zshrc` (add `export PATH="$PATH:$(go env GOPATH)/bin"` and run `source ~/.zshrc`).

   Option B installs the compiled binary into your Homebrew or local bin directory:

   ```bash
   # Apple Silicon (M1/M2/M3/M4)
   install -m 755 bin/ribosome-runner /opt/homebrew/bin/ribosome-runner

   # Intel Mac
   sudo install -m 755 bin/ribosome-runner /usr/local/bin/ribosome-runner
   ```

5. **Verify and uninstall:**

   ```bash
   ribosome-runner --version
   # To uninstall later, remove the installed binary, e.g.:
   rm -f "$(command -v ribosome-runner)"
   ```

   If you copy a pre-built binary from another machine and macOS Gatekeeper blocks execution, clear the quarantine attribute with `xattr -d com.apple.quarantine ./ribosome-runner`.

### Linux

1. **Install Go (if not installed):**

   Distribution packages (such as `apt install golang-go`) are often several releases behind `go.mod`. For a current release, install the official tarball from [go.dev/dl](https://go.dev/dl/) into `/usr/local/go` and add `/usr/local/go/bin` to your `PATH`, or use your distribution package manager if it ships a matching Go toolchain.

2. **Clone and build the binary:**

   ```bash
   git clone https://github.com/Johnkecops/ribosome-runner.git
   cd ribosome-runner

   # Using Make
   make build

   # Or directly with Go (CGO_ENABLED=0 produces a fully static binary)
   mkdir -p bin
   CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/ribosome-runner ./cmd/ribosome-runner
   ```

3. **Run directly:**

   ```bash
   ./bin/ribosome-runner
   ```

4. **Install globally or per user:**

   ```bash
   # System-wide install (available to all users)
   sudo install -m 755 bin/ribosome-runner /usr/local/bin/ribosome-runner

   # Per-user install without sudo
   mkdir -p ~/.local/bin
   install -m 755 bin/ribosome-runner ~/.local/bin/ribosome-runner
   ```

   If you use `~/.local/bin`, make sure `export PATH="$HOME/.local/bin:$PATH"` is in `~/.bashrc` or `~/.zshrc`. You can also run `go install -ldflags="-s -w" ./cmd/ribosome-runner` to place the binary in `$(go env GOPATH)/bin`.

5. **Verify and uninstall:**

   ```bash
   ribosome-runner --version
   # To uninstall:
   sudo rm -f /usr/local/bin/ribosome-runner   # or rm -f ~/.local/bin/ribosome-runner
   ```

### Windows

Use **Windows Terminal** with PowerShell for proper UTF-8 box-drawing characters and ANSI color support. If characters look garbled in legacy Command Prompt (`cmd.exe`), run `chcp 65001` first or launch the game with `--no-color`.

1. **Install Go (if not installed):**

   ```powershell
   winget install GoLang.Go
   ```

   Alternatively, run the `.msi` installer from [go.dev/dl](https://go.dev/dl/). Reopen PowerShell afterward and check `go version`.

2. **Clone and build the binary (PowerShell):**

   ```powershell
   git clone https://github.com/Johnkecops/ribosome-runner.git
   cd ribosome-runner
   New-Item -ItemType Directory -Force -Path bin | Out-Null
   go build -ldflags="-s -w" -o bin\ribosome-runner.exe .\cmd\ribosome-runner
   ```

3. **Run directly:**

   ```powershell
   .\bin\ribosome-runner.exe
   ```

4. **Install globally on your `PATH`:**

   The simplest method on Windows is `go install`, because the Go `.msi` installer adds `%USERPROFILE%\go\bin` to your user `PATH` automatically:

   ```powershell
   go install -ldflags="-s -w" .\cmd\ribosome-runner
   ```

   Open a new terminal window and run `ribosome-runner --version` from any directory.

   If you prefer a custom directory, copy `bin\ribosome-runner.exe` to a folder such as `C:\Users\<YourName>\bin\`, then add that folder to your user `Path` in **System Properties -> Environment Variables** (or run `[Environment]::SetEnvironmentVariable("Path", $env:Path + ";$HOME\bin", "User")` in PowerShell).

5. **Uninstall:**

   ```powershell
   Remove-Item "$env:USERPROFILE\go\bin\ribosome-runner.exe"
   ```

### Cross-compiling for other operating systems

Because Ribosome Runner has no CGo dependencies, Go can cross-compile native binaries for macOS, Linux, and Windows from any host OS.

On macOS or Linux using `Makefile`:

```bash
# Builds darwin/arm64, darwin/amd64, linux/amd64, and windows/amd64 in bin/
make build-all
```

Manual cross-compilation commands on macOS or Linux:

```bash
mkdir -p bin
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -ldflags="-s -w" -o bin/ribosome-runner-darwin-arm64 ./cmd/ribosome-runner
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -ldflags="-s -w" -o bin/ribosome-runner-darwin-amd64 ./cmd/ribosome-runner
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -ldflags="-s -w" -o bin/ribosome-runner-linux-amd64 ./cmd/ribosome-runner
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -ldflags="-s -w" -o bin/ribosome-runner-linux-arm64 ./cmd/ribosome-runner
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/ribosome-runner-windows-amd64.exe ./cmd/ribosome-runner
```

Manual cross-compilation from Windows PowerShell (for example, targeting Linux `amd64`):

```powershell
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o bin\ribosome-runner-linux-amd64 .\cmd\ribosome-runner
Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH
```

### Tests and benchmarks

```bash
# macOS / Linux (Makefile shortcuts)
make test
make bench

# All platforms (including Windows PowerShell)
go vet ./...
go test -v -race ./...
go test -bench=. -benchmem ./internal/bio/... ./internal/engine/...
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

Examples (replace `ribosome-runner` with `./bin/ribosome-runner` on macOS/Linux or `.\bin\ribosome-runner.exe` on Windows if not installed on `PATH`):

```bash
# Launch directly into Level 4 (GFP Chromophore Region) in Standard mode
ribosome-runner --mode standard --level 4 --start

# Practice rapid transcription at 1.5x speed in Endless mode with a fixed seed
ribosome-runner --mode sprint --endless --speed 1.5 --seed 42 --start

# Run in monochrome terminal mode
ribosome-runner --no-color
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
