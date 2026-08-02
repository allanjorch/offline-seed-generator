# Offline Seed & Passphrase Generator

A **fully self-contained, static Go binary** for air-gapped generation of:

- A **24-word BIP-39** English seed phrase  
- An **EFF Long Wordlist** Diceware passphrase (default 7 words)

You actively contribute entropy via the keyboard (timing + keystrokes). That is mixed with the OS CSPRNG through Go’s portable `crypto/rand`. Nothing is written to disk; nothing talks to the network.

See [SPEC.md](SPEC.md) for design intent and threat-model notes.

## Quick start

```bash
# Build a static binary
make static

# Interactive wizard (default)
./offline-seed-generator

# Seed only / passphrase only
./offline-seed-generator -seed
./offline-seed-generator -passphrase -words 8
```

Copy the binary onto a clean live USB, stay offline, write results on paper, power off when done.

## Why this exists

Hardware and firmware RNGs sometimes fail. This tool does **not** claim to beat good physical dice or a well-audited TRNG. Its value is being:

- self-contained (single static binary, wordlists embedded)
- transparent (clear entropy progress and conservative accounting)
- user-involved (you must type before anything is generated)
- easy to run on a throwaway live system

## Entropy model

| Source | Role |
|--------|------|
| Keyboard timing | Primary — ~1 bit credited per inter-keystroke interval |
| Keystroke content | Primary — ~0.5 bits credited per key (typing may be predictable) |
| `crypto/rand` | Always mixed (baseline / portability); **not** counted toward the user threshold |

Defaults:

- Target: **320 bits** of *conservatively estimated user entropy* (override with `-target-bits`)
- Minimum keystrokes: **32**
- You may keep typing after the bar is full; press **Enter** to continue
- Output bytes are derived with **HKDF-SHA256** over the transcript + fresh system salt

**Warning:** Keyboard-derived entropy is imperfect. Prefer a clean live environment. Do not type secrets you already care about during collection.

## CLI

```
offline-seed-generator                  # full wizard
offline-seed-generator -seed            # 24-word BIP-39 only
offline-seed-generator -passphrase      # Diceware only
offline-seed-generator -seed -passphrase
offline-seed-generator -words 8         # passphrase length (4–12)
offline-seed-generator -target-bits 256
offline-seed-generator -skip-verify     # wizard: skip word checks
offline-seed-generator -quiet           # secrets only on stdout
offline-seed-generator -verbose
offline-seed-generator -version
```

Non-interactive / scripted (for tests or automation — still needs enough stdin bytes under the same conservative accounting):

```bash
# Example only; on a real air-gapped machine, type on a TTY instead.
head -c 400 /dev/urandom | offline-seed-generator -seed -quiet
```

Note: the program never opens `/dev/urandom` itself; it uses `crypto/rand`. Piping from urandom is only an example of feeding stdin when there is no TTY.

## Build

Requirements: Go 1.22+ (module may select a newer toolchain automatically).

```bash
make static          # CGO_ENABLED=0 local binary
make test
make dist            # linux/darwin/windows amd64+arm64
```

Wordlists are embedded at compile time (`go:embed`):

- BIP-39 English (2048 words) — from the Bitcoin BIPs repository  
- EFF Large / Long list (7776 words)

## Layout

```
main.go                 CLI entry + flags
internal/entropy/       Pool, HKDF, keyboard collection
internal/bip39/         BIP-39 mnemonic (stdlib only)
internal/diceware/      EFF Diceware generation
internal/wizard/        Interactive guided flow
internal/ui/            Terminal presentation helpers
data/                   Source copies of wordlists
SPEC.md                 Original product specification
```

## Security notes

- Optimized for **live + power-off** workflows; residual RAM risk is accepted under that model.
- No network code, no persistent storage of results.
- Verification in the wizard can re-check selected seed words and the BIP-39 checksum.
- Audit the small codebase; BIP-39 and Diceware are implemented here without third-party crypto libraries (stdlib + `golang.org/x/term` for raw keyboard mode only).

## License

Use and review freely for personal offline key generation. Wordlists retain their upstream licenses (BIP-39 / EFF).
