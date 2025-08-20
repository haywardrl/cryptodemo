package main

/*
demos.go — small animated demos for explaining concepts without slides.

Included:
- DemoCaesar: rotating alphabet + typewriter brute-force.
- DemoFreq: growing letter-frequency bars for a given text.
- DemoAvalanche: SHA-256 hashes printed with differences highlighted; bit count.
- DemoVigenereIC: animated Index of Coincidence over key lengths (1..N).
*/

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

// DemoCaesar shows a rotating alphabet and an animated brute-force for "KHOOR ZRUOG".
func DemoCaesar() {
	fmt.Print(ansiHide, ansiClear, ansiHome)
	defer fmt.Print(ansiShow)

	plain := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	fmt.Print(mv(1, 1), ansiBold, "Caesar Shift Visual", ansiReset)
	fmt.Print(mv(2, 1), "Plain : ", ansiDim, plain, ansiReset)

	for s := 0; s < 26; s++ {
		shifted := caesar(plain, s)
		fmt.Print(mv(3, 1), "Shift : ", fmt.Sprintf("%2d", s), "        ")
		fmt.Print(mv(4, 1), "Cipher: ", ansiGreen, shifted, ansiReset, "   ")
		time.Sleep(70 * time.Millisecond)
	}

	// quick brute-force animation on a sample
	ciphertext := "KHOOR ZRUOG"
	fmt.Print(mv(6, 1), ansiBold, "Brute-force Crack:", ansiReset, " ciphertext: ", ansiCyan, ciphertext, ansiReset)
	row := 8
	for s := 1; s < 10; s++ {
		cand := caesar(ciphertext, -s)
		fmt.Print(mv(row, 1), "shift=", fmt.Sprintf("%2d", s), "  ")
		for _, r := range cand {
			fmt.Printf("%c", r)
			time.Sleep(6 * time.Millisecond)
		}
		row++
	}
	// jump to the correct one
	correct := caesar(ciphertext, -3)
	fmt.Print(mv(row+1, 1), ansiYellow, "shift= 3  ", correct, ansiReset)
	time.Sleep(700 * time.Millisecond)
}

// DemoCaesarWheel animates a simple "substitution wheel" for a Caesar shift.
// It shows two rings (outer A..Z, inner shifted mapping), then walks a word letter-by-letter
// drawing arrows to the mapped ciphertext letters. It's terminal-friendly (rows of text + colors),
// not a literal circle, so it works in any ANSI-capable terminal.
func DemoCaesarWheel(shift int, word string, delay time.Duration) {
	fmt.Print(ansiHide, ansiClear, ansiHome)
	defer fmt.Print(ansiShow)

	// sanitize shift
	s := ((shift % 26) + 26) % 26
	outer := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	inner := caesar(outer, s)

	// Title
	fmt.Print(mv(1, 1), ansiBold, "Caesar “Wheel” (Shift=", s, ")", ansiReset)
	fmt.Print(mv(2, 1), ansiDim, "Outer = plaintext alphabet, Inner = shifted mapping", ansiReset)

	// We'll animate with a subtle spinner, then step through the sample word.
	spinner := []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}

	// Show the rings a few frames so the mapping is clear
	for t := 0; t < 24; t++ {
		sp := spinner[t%len(spinner)]
		fmt.Print(mv(4, 1), string(sp), "  Outer: ", ansiCyan, outer, ansiReset, "   ")
		fmt.Print(mv(5, 1), "   Inner: ", ansiGreen, inner, ansiReset, "   ")
		// guide row to suggest “wheel”
		fmt.Print(mv(6, 1), ansiGray, "        |__________________________mapping__________________________|", ansiReset)
		time.Sleep(delay / 5) // spinner speed
	}

	// Now step through the word letter-by-letter with an arrow animation.
	w := strings.ToUpper(word)
	rowStart := 8
	fmt.Print(mv(rowStart, 1), ansiBold, "Encrypting: ", ansiReset, ansiCyan, w, ansiReset, "  (shift=", s, ")")
	fmt.Print(mv(rowStart+1, 1), "Result    : ")

	// Build result progressively
	result := strings.Builder{}
	for idx, r := range w {
		// Clear the arrow area for this frame
		fmt.Print(mv(rowStart+3, 1), "                                                                    ")
		fmt.Print(mv(rowStart+4, 1), "                                                                    ")

		// Locate plaintext index if letter
		if r >= 'A' && r <= 'Z' {
			pi := int(r - 'A')
			ci := (pi + s) % 26
			pch := outer[pi]
			cch := inner[pi] // mapped char lives at SAME index in inner

			// Reprint rings but highlight the two involved letters
			fmt.Print(mv(4, 1), "   Outer: ")
			for i := 0; i < 26; i++ {
				ch := outer[i]
				if i == pi {
					fmt.Print(ansiYellow, string(ch), ansiReset)
				} else {
					fmt.Print(ansiCyan, string(ch), ansiReset)
				}
			}
			fmt.Print("   ")

			fmt.Print(mv(5, 1), "   Inner: ")
			for i := 0; i < 26; i++ {
				ch := inner[i]
				// ✅ highlight the mapped letter at index pi (NOT ci)
				if i == pi {
					fmt.Print(ansiYellow, string(ch), ansiReset)
				} else {
					fmt.Print(ansiGreen, string(ch), ansiReset)
				}
			}
			fmt.Print("   ")

			// Arrow hint from plaintext to ciphertext (purely visual cue)
			arrow := "↓"
			if ci < pi {
				arrow = "↑"
			}
			fmt.Print(mv(rowStart+3, 1),
				"Mapping: ", string(pch), "  ", ansiYellow, arrow, ansiReset,
				"  ", ansiGreen, string(cch), ansiReset,
				"    (", string(pch), " → ", string(cch), ")      ")

			// Typewriter the character into the result
			result.WriteByte(byte(cch))
			fmt.Print(mv(rowStart+1, 13), ansiGreen, result.String(), ansiReset)
			// blink caret
			fmt.Print(ansiBold, "_", ansiReset)
			time.Sleep(delay) // main per-letter delay
			// erase caret
			fmt.Print(mv(rowStart+1, 13+len(result.String())), " ")
		} else {
			// non letter: copy through, no mapping
			result.WriteRune(r)
			fmt.Print(mv(rowStart+1, 13), ansiGreen, result.String(), ansiReset)
			time.Sleep(delay / 2)
		}

		// slight pause between letters
		if idx < len(w)-1 {
			time.Sleep(delay / 3)
		}
	}

	fmt.Print(mv(rowStart+6, 1), ansiDim, "Done. ", ansiReset,
		"Plain ", ansiCyan, w, ansiReset, "  →  Cipher ", ansiGreen, result.String(), ansiReset)
	time.Sleep(delay * 2)
}

// DemoFreq animates letter frequency bars growing for the provided text.
func DemoFreq(text string) {
	fmt.Print(ansiHide, ansiClear, ansiHome)
	defer fmt.Print(ansiShow)

	fmt.Print(mv(1, 1), ansiBold, "Letter Frequency (animated)", ansiReset)
	counts := freqCount(text)
	max := 0
	for _, n := range counts {
		if n > max {
			max = n
		}
	}

	for h := 1; h <= 40; h++ { // grow bars
		for i := 0; i < 26; i++ {
			bar := counts[i] * h / 40
			line := strings.Repeat("█", bar)
			fmt.Print(mv(3+i, 1))
			fmt.Printf("%c %3d | %s%s", 'A'+i, counts[i], ansiBlue, line)
			fmt.Print(ansiReset, "        ")
		}
		time.Sleep(18 * time.Millisecond)
	}
}

// DemoAvalanche prints two SHA-256 hashes with changed nybbles highlighted
// and counts flipped bits to quantify the avalanche effect.
func DemoAvalanche(a, b string) {
	fmt.Print(ansiHide, ansiClear, ansiHome)
	defer fmt.Print(ansiShow)

	fmt.Print(mv(1, 1), ansiBold, "Avalanche Effect (SHA-256)", ansiReset)
	fmt.Print(mv(3, 1), "Text 1: ", ansiCyan, a, ansiReset)
	fmt.Print(mv(4, 1), "Text 2: ", ansiMagenta, b, ansiReset)

	h1 := sha256Hex(a)
	h2 := sha256Hex(b)

	fmt.Print(mv(6, 1), "Hash 1: ")
	for i := 0; i < len(h1); i++ {
		time.Sleep(3 * time.Millisecond)
		if i < len(h2) && h1[i] != h2[i] {
			fmt.Printf("%s%c%s", ansiYellow, h1[i], ansiReset)
		} else {
			fmt.Printf("%s%c%s", ansiGreen, h1[i], ansiReset)
		}
	}

	fmt.Print(mv(7, 1), "Hash 2: ")
	for i := 0; i < len(h2); i++ {
		time.Sleep(3 * time.Millisecond)
		if i < len(h1) && h2[i] != h1[i] {
			fmt.Printf("%s%c%s", ansiYellow, h2[i], ansiReset)
		} else {
			fmt.Printf("%s%c%s", ansiGreen, h2[i], ansiReset)
		}
	}

	// bit delta (count 1-bits in XOR)
	bits1 := sha256.Sum256([]byte(a))
	bits2 := sha256.Sum256([]byte(b))
	diff := 0
	for i := 0; i < len(bits1); i++ {
		x := bits1[i] ^ bits2[i]
		for x > 0 {
			diff++
			x &= x - 1
		}
	}
	fmt.Print(mv(9, 1), "Bits changed: ", ansiBold, fmt.Sprintf("%d/256", diff), ansiReset,
		"  (", fmt.Sprintf("%.1f%%", float64(diff)/256.0*100.0), ")")
}

// ---- Vigenère key-length hint via Index of Coincidence (IC) ----

// DemoVigenereIC computes the average IC for assumed key lengths 1..maxK,
// and animates a small bar chart. A peak often appears at the true key length.
func DemoVigenereIC(ciphertext string, maxK int) {
	fmt.Print(ansiHide, ansiClear, ansiHome)
	defer fmt.Print(ansiShow)

	fmt.Print(mv(1, 1), ansiBold, "Vigenère Key-Length Hint (Friedman / IC)", ansiReset)
	fmt.Print(mv(2, 1), ansiDim, "Higher bars suggest a more likely key length.", ansiReset)

	// Precompute IC for each k
	ics := make([]float64, maxK+1)
	for k := 1; k <= maxK; k++ {
		ics[k] = avgIC(ciphertext, k)
	}

	// Find maximum IC to scale bars
	maxIC := 0.0
	for k := 1; k <= maxK; k++ {
		if ics[k] > maxIC {
			maxIC = ics[k]
		}
	}
	if maxIC == 0 {
		maxIC = 1
	}

	// Animate the bars
	for step := 1; step <= 40; step++ {
		for k := 1; k <= maxK; k++ {
			height := int(ics[k] / maxIC * float64(step))
			bar := strings.Repeat("█", height)
			fmt.Print(mv(4+k, 1))
			fmt.Printf("k=%2d  IC=%.3f | %s%s", k, ics[k], ansiCyan, bar)
			fmt.Print(ansiReset, "        ")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// avgIC computes the average Index of Coincidence across k cosets.
func avgIC(ct string, k int) float64 {
	if k <= 0 {
		return 0
	}
	upper := strings.ToUpper(ct)
	// Split into k cosets: positions i where i % k == 0,1,2...
	cosets := make([]string, k)
	idx := 0
	for _, r := range upper {
		if r >= 'A' && r <= 'Z' {
			cosets[idx%k] += string(r)
			idx++
		}
	}
	// IC for each coset, average them
	sum := 0.0
	count := 0
	for _, s := range cosets {
		if len(s) == 0 {
			continue
		}
		sum += IC(s)
		count++
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// IC (Index of Coincidence) for a string over A..Z
func IC(s string) float64 {
	counts := freqCount(s)
	n := 0
	for _, c := range counts {
		n += c
	}
	if n <= 1 {
		return 0
	}
	num := 0
	for _, c := range counts {
		num += c * (c - 1)
	}
	den := n * (n - 1)
	return float64(num) / float64(den)
}
