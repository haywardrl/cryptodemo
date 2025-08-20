package main

/*
ciphers.go — classic cipher implementations + frequency tools + auto-crack.

Highlights:
- Caesar + Vigenère implementations (case preserved; non-letters untouched).
- Frequency count for A..Z.
- Chi-square scoring + small heuristics for short-text Caesar auto-crack.
*/

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// -------- Caesar --------

// caesarShift shifts an alphabetic rune by "shift" positions, preserving case.
// Non-letters are returned unchanged.
func caesarShift(r rune, shift int) rune {
	shift = ((shift % 26) + 26) % 26
	if 'A' <= r && r <= 'Z' {
		return 'A' + (r-'A'+rune(shift))%26
	}
	if 'a' <= r && r <= 'z' {
		return 'a' + (r-'a'+rune(shift))%26
	}
	return r
}

// caesar applies a Caesar shift to every letter in the string.
func caesar(text string, shift int) string {
	out := make([]rune, 0, len(text))
	for _, r := range text {
		out = append(out, caesarShift(r, shift))
	}
	return string(out)
}

// -------- Vigenere --------

// normalizeKey maps letters A..Z to shifts 0..25 (ignores non-letters).
func normalizeKey(k string) []int {
	k = strings.ToUpper(k)
	var ks []int
	for _, r := range k {
		if 'A' <= r && r <= 'Z' {
			ks = append(ks, int(r-'A'))
		}
	}
	return ks
}

// vigenere encrypts/decrypts using key; encrypt=true for enc, false for dec.
func vigenere(text, key string, encrypt bool) string {
	k := normalizeKey(key)
	if len(k) == 0 {
		return text // fail-soft if no key
	}
	out := []rune{}
	j := 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			shift := k[j%len(k)]
			if !encrypt {
				shift = -shift
			}
			if 'A' <= r && r <= 'Z' {
				base := 'A'
				out = append(out, base+((r-base+rune(shift))+26*10)%26)
			} else if 'a' <= r && r <= 'z' {
				base := 'a'
				out = append(out, base+((r-base+rune(shift))+26*10)%26)
			} else {
				out = append(out, r)
			}
			j++
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}

// -------- Frequency & Chi-Square --------

// freqCount counts A..Z in uppercase view of text.
func freqCount(text string) [26]int {
	var c [26]int
	for _, r := range strings.ToUpper(text) {
		if 'A' <= r && r <= 'Z' {
			c[r-'A']++
		}
	}
	return c
}

// freqBar returns a simple ASCII bar scaled to up to 40 characters.
func freqBar(n, max int) string {
	if max == 0 {
		return ""
	}
	width := n * 40 / max
	return strings.Repeat("█", width)
}

// runFreq prints a tidy frequency table and a mini bar for each letter.
func runFreq(text string) {
	c := freqCount(text)
	max := 0
	total := 0
	for _, n := range c {
		if n > max {
			max = n
		}
		total += n
	}
	fmt.Printf("Total letters: %d\n", total)
	for i := 0; i < 26; i++ {
		letter := rune('A' + i)
		fmt.Printf("%c %5d %s\n", letter, c[i], freqBar(c[i], max))
	}
}

// English letter frequencies roughly (in percent).
// (Close enough for demo; different tables exist)
var engFreq = [26]float64{
	8.167, 1.492, 2.782, 4.253, 12.702, 2.228, 2.015, 6.094, 6.966, 0.153, 0.772, 4.025, 2.406,
	6.749, 7.507, 1.929, 0.095, 5.987, 6.327, 9.056, 2.758, 0.978, 2.360, 0.150, 1.974, 0.074,
}

// chiSquare compares observed counts vs. expected English frequencies.
func chiSquare(text string) float64 {
	counts := freqCount(text)
	total := 0
	for _, n := range counts {
		total += n
	}
	if total == 0 {
		return math.Inf(1) // avoid div by zero; treat as very bad score
	}
	var chi float64
	for i := 0; i < 26; i++ {
		expected := engFreq[i] * float64(total) / 100.0
		diff := float64(counts[i]) - expected
		chi += diff * diff / expected
	}
	return chi
}

// ---- Small heuristics to improve short-text Caesar auto-crack ----

// tiny word list + demo words (expand if you like)
var verySmallWordlist = map[string]struct{}{
	// Top function words / pronouns / preps / articles
	"the": {}, "be": {}, "to": {}, "of": {}, "and": {}, "a": {}, "in": {}, "that": {}, "have": {}, "i": {},
	"it": {}, "for": {}, "not": {}, "on": {}, "with": {}, "he": {}, "as": {}, "you": {}, "do": {}, "at": {},
	"this": {}, "but": {}, "his": {}, "by": {}, "from": {}, "they": {}, "we": {}, "say": {}, "her": {}, "she": {},
	"or": {}, "an": {}, "will": {}, "my": {}, "one": {}, "all": {}, "would": {}, "there": {}, "their": {},
	"what": {}, "so": {}, "up": {}, "out": {}, "if": {}, "about": {}, "who": {}, "get": {}, "which": {}, "go": {},
	"me": {}, "when": {}, "make": {}, "can": {}, "like": {}, "time": {}, "no": {}, "just": {}, "him": {},
	"know": {}, "take": {}, "people": {}, "into": {}, "year": {}, "your": {}, "good": {}, "some": {}, "could": {},
	"them": {}, "see": {}, "other": {}, "than": {}, "then": {}, "now": {}, "look": {}, "only": {}, "come": {},
	"its": {}, "over": {}, "think": {}, "also": {}, "back": {}, "after": {}, "use": {}, "two": {}, "how": {},
	"our": {}, "work": {}, "first": {}, "well": {}, "way": {}, "even": {}, "new": {}, "want": {}, "because": {},
	"any": {}, "these": {}, "give": {}, "day": {}, "most": {}, "us": {},
	// extra connective/common forms
	"is": {}, "are": {}, "was": {}, "were": {}, "had": {}, "has": {}, "did": {}, "does": {}, "been": {},
	"more": {}, "very": {}, "many": {}, "much": {}, "another": {}, "each": {}, "every": {}, "few": {}, "high": {},
	// demo-friendly
	"hello": {}, "world": {},
}

// wordBonus: reward presence of common words and word-like tokens.
func wordBonus(s string) float64 {
	s = strings.ToLower(s)
	tok := strings.FieldsFunc(s, func(r rune) bool { return r < 'a' || r > 'z' })
	bonus := 0.0
	for _, t := range tok {
		if len(t) == 0 {
			continue
		}
		if _, ok := verySmallWordlist[t]; ok {
			bonus += 1.0
		}
		// reward longer alphabetic tokens lightly
		if len(t) >= 4 {
			allAlpha := true
			for _, r := range t {
				if r < 'a' || r > 'z' {
					allAlpha = false
					break
				}
			}
			if allAlpha {
				bonus += 0.15
			}
		}
	}
	return bonus
}

// vowelBonus: English tends to have a reasonable vowel ratio.
func vowelBonus(s string) float64 {
	s = strings.ToLower(s)
	vowels, letters := 0, 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			letters++
			switch r {
			case 'a', 'e', 'i', 'o', 'u', 'y':
				vowels++
			}
		}
	}
	if letters == 0 {
		return 0
	}
	ratio := float64(vowels) / float64(letters) // rough target ~0.40–0.45
	b := 0.0
	if ratio > 0.30 {
		b += 0.2
	}
	if ratio > 0.35 {
		b += 0.2
	}
	if ratio > 0.40 {
		b += 0.2
	}
	if ratio > 0.45 {
		b += 0.2
	}
	if ratio > 0.50 {
		b += 0.1
	}
	return b
}

// CaesarAutoCrack tries all 25 shifts and returns the best by a combined score:
// chi-square (lower better) minus heuristic bonuses (higher better).
func CaesarAutoCrack(ciphertext string) (bestShift int, scores [26]float64) {
	bestShift = 1
	bestScore := math.Inf(1)
	for s := 1; s < 26; s++ {
		plain := caesar(ciphertext, -s)
		chi := chiSquare(plain)
		wb := wordBonus(plain)
		vb := vowelBonus(plain)
		combined := chi - 2.0*wb - 0.5*vb
		scores[s] = combined
		if combined < bestScore {
			bestScore = combined
			bestShift = s
		}
	}
	return bestShift, scores
}

// Wrappers used by main.go for encrypt/decrypt
func runEncrypt(cipher string, shift int, key, input string) string {
	switch strings.ToLower(cipher) {
	case "caesar":
		return caesar(input, shift)
	case "vigenere":
		if key == "" {
			return "error: --key is required for vigenere"
		}
		return vigenere(input, key, true)
	default:
		return "error: unknown cipher"
	}
}

func runDecrypt(cipher string, shift int, key, input string) string {
	switch strings.ToLower(cipher) {
	case "caesar":
		return caesar(input, -shift)
	case "vigenere":
		if key == "" {
			return "error: --key is required for vigenere"
		}
		return vigenere(input, key, false)
	default:
		return "error: unknown cipher"
	}
}
