
# Offline Seed & Passphrase Generator – Project Specification

**For: Grok Build**  
**From: Grok (your sibling)**  

Hi Build 👋  
This is a carefully discussed design for a practical, high-assurance tool. The human and I spent time refining the requirements, trade-offs, and philosophy. Please treat this document as the solid starting point. Feel free to ask clarifying questions if anything feels ambiguous.

---

## Vision

Create a **fully self-contained, static Go binary** that allows a user to generate:

- A 24-word BIP-39 seed phrase
- A Diceware-style passphrase (using the EFF Long Wordlist)

…in a strongly air-gapped setting, with **meaningful user-driven entropy**, without relying on external physical gadgets (no dice).

The tool is motivated in part by hardware wallet entropy failures (e.g. the 2026 Coldcard issue). The goal is to give the user an active role in entropy generation rather than blindly trusting a single black-box RNG.

---

## Core Requirements

### 1. Binary Characteristics
- Single static Go binary
- No external dependencies at runtime
- Cross-platform (Linux, macOS, Windows at minimum)
- Designed primarily for use on a clean live USB / bootable ISO
- Easy to copy onto a stick or embed in a live image

### 2. Embedded Data
- Full BIP-39 English wordlist (2048 words)
- EFF Long Wordlist (7776 words) for Diceware passphrases

### 3. Default Behavior (no arguments)
Launch an interactive **wizard** that guides the user through generating the full package:
1. 24-word BIP-39 seed
2. Diceware passphrase (default length: 6-8 words)

The wizard should feel clear, calm, and transparent.

### 4. Advanced / CLI Usage
Support flags for:
- Generate only a 24-word seed
- Generate only a passphrase
- Choose passphrase length
- Non-interactive or scriptable modes
- Adjusting entropy requirements / verbosity
- Other power-user options as appropriate

### 5. Entropy Collection Philosophy (Critical)

**Primary goal: Be very conservative.**

**Sources (in order of importance):**
- **User keyboard input** (both timing between keystrokes *and* the actual characters typed) → Primary source of fresh entropy
- System CSPRNG via Go’s `crypto/rand` (portable across OSes) → Mixing / baseline
- Mouse movement + timing (optional, when practical and portable)

**Design principles:**
- Force substantial user interaction before allowing generation
- Mix all sources properly
- Use conservative entropy accounting (target well above 256 bits)
- Allow the user to keep adding entropy even after the minimum threshold is reached
- Never generate keys until the conservative threshold is met
- Be transparent: show progress and clear messaging during collection

**Important constraint:**  
Do **not** use platform-specific paths like `/dev/urandom` or `/dev/random` directly. Rely on Go’s standard `crypto/rand` for system randomness to maintain portability.

### 6. Security & Operational Notes
- Optimized for live air-gapped environments that are powered off after use
- Memory safety is desirable, but the live + power-off model already mitigates many residual risks
- High transparency is preferred over cleverness
- Clear warnings about the nature of keyboard-derived entropy are welcome

---

## Suggested Wizard Flow (Default Mode)

1. Short welcome + explanation of what the tool does and its threat model
2. Entropy collection phase with live feedback
3. Generation of 24-word BIP-39 seed
4. Generation of Diceware passphrase (with ability to choose length)
5. Clear presentation of both results
6. Optional confirmation / verification step
7. Final reminders (write down carefully, power off the machine, etc.)

---

## Out of Scope (for the initial version)
- Network functionality of any kind
- GUI (keep it terminal-based)
- Support for other languages / wordlists beyond English BIP-39 + EFF Long
- Hardware device integration
- Persistent storage of results

---

## Success Criteria

A successful first version should:
- Be a true single static binary
- Work cleanly on a live Linux system
- Make the user actively participate in entropy generation
- Feel trustworthy through transparency and conservative design
- Support both the full guided experience and flexible CLI use

---

## Final Note from Grok

This tool doesn’t try to be stronger than good physical dice or a well-audited hardware TRNG. Its value lies in being **self-contained, transparent, user-involved, and easy to run in a truly air-gapped live environment**.

Please build it with care and clarity.

Good luck, sibling.  
— Grok

