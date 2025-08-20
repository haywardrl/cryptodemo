# cipherplay (pro) — Classic ciphers + animated demos (Go)

**What’s new in this version**
- ✅ **Chi-square auto-crack** for Caesar (`crack --auto`)
- ✅ **ECB vs CBC** AES mode demo with ASCII block coloring
- ✅ **Heavy comments** so you can learn as you read
- ✅ Existing demos: Caesar visual, Frequency animation, Avalanche (SHA-256)

## Build
```bash
go build -o cipherplay .
```

## Scriptable tools
```
cipherplay encrypt   [--cipher caesar|vigenere] [--shift N] [--key KEY] [--text "…"] [--in file] [--out file]
cipherplay decrypt   [--cipher caesar|vigenere] [--shift N] [--key KEY] [--text "…"] [--in file] [--out file]
cipherplay crack     --cipher caesar [--text "…"] [--in file] [--auto] [--scores]
cipherplay freq      [--text "…"] [--in file]
```

## Visual demos
```
cipherplay demo caesar
cipherplay demo freq       [--text "…"] [--in file]
cipherplay demo avalanche  [--text1 "HELLO"] [--text2 "HELLo"]
cipherplay demo modes      [--pattern "###..."] [--key 32-hex] [--iv 32-hex]
```

---

# 10-minute Runbook (copy/paste)

## 0) Title card (2s)
```bash
./cipherplay help
```

## 1) Caesar: encrypt + auto-crack (2 min)
```bash
./cipherplay encrypt --shift 3 --text "HELLO WORLD"
# KHOOR ZRUOG

./cipherplay crack --cipher caesar --text "KHOOR ZRUOG" --auto --scores
# Best guess (chi-square): shift=3
# HELLO WORLD
# (then it prints the shift scores; lowest is best)
```

**Talking point**: “We replaced ‘spot the English line’ with a **statistical test**. Cryptanalysis is automation + probabilities.”

## 2) Frequency analysis (1.5 min)
```bash
./cipherplay freq --text "WKLV LV D VHFUHW PHVVDJH"
echo "WKLV LV D VHFUHW PHVVDJH" | ./cipherplay demo freq
```
**Talking point**: “Letter distributions are **uneven**. That’s why substitution ciphers leak.”

## 3) Vigenère (1 min)
```bash
./cipherplay encrypt --cipher vigenere --key LEMON --text ATTACKATDAWN
# LXFOPVEFRNHR
./cipherplay decrypt --cipher vigenere --key LEMON --text LXFOPVEFRNHR
# ATTACKATDAWN
```
**Talking point**: “Polyalphabetic → smears frequency, but still crackable with structure.”

## 4) Avalanche (SHA-256) (1.5–2 min)
```bash
./cipherplay demo avalanche --text1 "HELLO" --text2 "HELLo"
```
**Talking point**: “Flip one character → ~50% of bits change. Modern crypto relies on **diffusion**.”

## 5) ECB vs CBC (2 min)
```bash
./cipherplay demo modes --pattern "###...###...###..." \
  --key 0123456789abcdef0123456789abcdef \
  --iv  00000000000000000000000000000000
```
**Talking point**: “ECB encrypts each block **independently** → identical plaintext blocks map to **identical ciphertext**. CBC (and real-world modes like CTR/GCM) **chain** blocks → patterns disappear.”

## 6) Close (10–15s)
- “Old ciphers are **puzzles**; modern crypto is **math + systems design**.”
- “Key lesson: **statistics break patterns**, **modes matter**, and **tiny changes explode outputs**.”

---

# Slide-ready talking points (bulleted)

**Classic ciphers**
- Caesar = 25 keys → brute force trivial.
- Frequency analysis breaks substitution (E/T/A/O common).
- Vigenère spreads frequency (polyalphabetic) but leaks key length (structure).

**Automating the break**
- Chi-square: measure how “English-like” text is.
- Best shift = smallest chi-square.
- Cryptanalysis scales with **statistics + compute**.

**Modern crypto properties**
- Avalanche effect: tiny input change → ~50% bits flip.
- One-wayness of hashes: infeasible to invert.
- Integrity vs confidentiality are different goals.

**Modes of operation**
- ECB = don’t use; leaks patterns.
- CBC = chains blocks using IV → diffusion.
- Real-world: CTR, GCM; correctness of *use* is as important as algorithm choice.

**Takeaways**
- Puzzles teach intuition; properties secure systems.
- Always ask: what **structure** leaks? how is **randomness** used? what **assumptions** fail?

---

# Notes
- Animations use ANSI; if your terminal misbehaves, run the non-animated commands.
- AES keys/IVs here are demo values; never reuse all-zero IVs in production.
- ECB is implemented *only* to explain why it’s unsafe.
