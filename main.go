package main

/*
cipherplay — Classic cipher playground + animated demos (Go)

What’s inside:
- Caesar: encrypt/decrypt + crack, and an animated explainer.
- Vigenère: encrypt/decrypt, plus a key-length hint demo (Friedman/IC).
- Frequency: static counts + animated bars.
- Avalanche (SHA-256): shows a modern crypto “wow” property.
- Chi-square + small heuristics: auto-pick the best Caesar shift on short texts.

Design goals:
- Minimal dependencies (none external): just ANSI escape codes for animation.
- CLI-first UX with subcommands for clean, predictable demos.
*/

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	// ---------- BASIC TOOLS (scriptable, non-animated) ----------
	case "encrypt", "decrypt", "crack", "freq":
		fs := flag.NewFlagSet(cmd, flag.ExitOnError)
		cipher := fs.String("cipher", "caesar", "cipher: caesar|vigenere")
		shift := fs.Int("shift", 3, "shift for caesar (0-25)")
		key := fs.String("key", "", "key for vigenere (letters only)")
		text := fs.String("text", "", "input text (if empty, read from stdin)")
		infile := fs.String("in", "", "read text from file (overrides --text)")
		outfile := fs.String("out", "", "write result to file instead of stdout")

		// Caesar auto-crack flags
		auto := fs.Bool("auto", false, "for 'crack caesar': auto-pick best shift with scoring")
		showScores := fs.Bool("scores", false, "with --auto, print per-shift scores")

		_ = fs.Parse(os.Args[2:])

		// Input selection precedence: --in > --text > stdin
		input := *text
		if *infile != "" {
			b, err := os.ReadFile(*infile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "read file: %v\n", err)
				os.Exit(1)
			}
			input = string(b)
		}
		if input == "" {
			input = mustReadStdin()
		}

		var result string
		switch cmd {
		case "encrypt":
			result = runEncrypt(*cipher, *shift, *key, input)
		case "decrypt":
			result = runDecrypt(*cipher, *shift, *key, input)
		case "crack":
			if strings.ToLower(*cipher) != "caesar" {
				fmt.Println("error: crack is only implemented for caesar")
				return
			}
			if *auto {
				bestShift, scores := CaesarAutoCrack(input)
				fmt.Printf("Best guess (combined score): shift=%d\n", bestShift)
				fmt.Println(caesar(input, -bestShift))
				if *showScores {
					fmt.Println("\nScores by shift (lower is better):")
					for s := 1; s < 26; s++ {
						fmt.Printf("shift=%2d  %.2f\n", s, scores[s])
					}
				}
				return
			}
			// fallback: print all 25 candidates
			for s := 1; s < 26; s++ {
				fmt.Printf("shift=%2d  %s\n", s, caesar(input, -s))
			}
			return

		case "freq":
			runFreq(input)
			return
		}

		if *outfile != "" {
			if err := os.WriteFile(*outfile, []byte(result), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "write file: %v\n", err)
				os.Exit(1)
			}
		} else {
			fmt.Println(result)
		}

	// ---------- VISUAL DEMOS (animated, ANSI) ----------
	case "demo":
		if len(os.Args) < 3 {
			demoUsage()
			return
		}
		sub := os.Args[2]
		switch sub {
		case "caesar":
			DemoCaesar()

		case "caesar-wheel":
			fs := flag.NewFlagSet("demo caesar-wheel", flag.ExitOnError)
			shift := fs.Int("shift", 3, "Caesar shift to visualize")
			word := fs.String("word", "HELLO", "Word to step through")
			delay := fs.Int("delay", 600, "Base delay in ms for the animation (higher = slower)")
			_ = fs.Parse(os.Args[3:])
			DemoCaesarWheel(*shift, *word, time.Duration(*delay)*time.Millisecond)

		case "freq":
			// Demo frequency supports --file or --in (both override --text), then stdin.
			fs := flag.NewFlagSet("demo freq", flag.ExitOnError)
			text := fs.String("text", "", "input text (if empty, read from stdin)")
			file := fs.String("file", "", "read text from file (overrides --text)")
			infile := fs.String("in", "", "alias of --file for backward-compat")
			_ = fs.Parse(os.Args[3:])
			input := *text
			if *file != "" || *infile != "" {
				path := *file
				if path == "" {
					path = *infile
				}
				b, err := os.ReadFile(path)
				if err != nil {
					fmt.Fprintf(os.Stderr, "read file: %v\n", err)
					os.Exit(1)
				}
				input = string(b)
			}
			if input == "" {
				input = mustReadStdin()
			}
			if strings.TrimSpace(input) == "" {
				input = "WKLV LV D VHFUHW PHVVDJH" // default sample
			}
			DemoFreq(input)

		case "avalanche":
			// Avalanche supports direct texts, or --file1/--file2, or --in with first two non-empty lines.
			fs := flag.NewFlagSet("demo avalanche", flag.ExitOnError)
			t1 := fs.String("text1", "HELLO", "first text")
			t2 := fs.String("text2", "HELLo", "second text (slightly changed)")
			file1 := fs.String("file1", "", "read first text from file")
			file2 := fs.String("file2", "", "read second text from file")
			infile := fs.String("in", "", "read first two non-empty lines as text1 and text2")
			_ = fs.Parse(os.Args[3:])

			// precedence: file1/file2 > in(two-lines) > text1/text2
			a, b := *t1, *t2
			if *file1 != "" {
				if data, err := os.ReadFile(*file1); err == nil {
					a = string(data)
				} else {
					fmt.Fprintf(os.Stderr, "read file1: %v\n", err)
					os.Exit(1)
				}
			}
			if *file2 != "" {
				if data, err := os.ReadFile(*file2); err == nil {
					b = string(data)
				} else {
					fmt.Fprintf(os.Stderr, "read file2: %v\n", err)
					os.Exit(1)
				}
			}
			if *file1 == "" && *file2 == "" && *infile != "" {
				data, err := os.ReadFile(*infile)
				if err != nil {
					fmt.Fprintf(os.Stderr, "read in: %v\n", err)
					os.Exit(1)
				}
				lines := splitNonEmptyLines(string(data))
				if len(lines) >= 1 {
					a = lines[0]
				}
				if len(lines) >= 2 {
					b = lines[1]
				}
			}

			DemoAvalanche(a, b)

		case "vigenere-ic":
			// Animated Index of Coincidence over candidate key lengths 1..12
			fs := flag.NewFlagSet("demo vigenere-ic", flag.ExitOnError)
			text := fs.String("text", "", "ciphertext (if empty, read from stdin)")
			file := fs.String("file", "", "read ciphertext from file (overrides --text)")
			infile := fs.String("in", "", "alias of --file for backward-compat")
			maxk := fs.Int("maxk", 12, "max key length to test")
			_ = fs.Parse(os.Args[3:])
			input := *text
			if *file != "" || *infile != "" {
				path := *file
				if path == "" {
					path = *infile
				}
				b, err := os.ReadFile(path)
				if err != nil {
					fmt.Fprintf(os.Stderr, "read file: %v\n", err)
					os.Exit(1)
				}
				input = string(b)
			}
			if input == "" {
				input = mustReadStdin()
			}
			if strings.TrimSpace(input) == "" {
				// fallback: small Vigenère sample (LEMON on ATTACKATDAWN)
				input = "LXFOPVEFRNHR"
			}
			DemoVigenereIC(input, *maxk)

		default:
			demoUsage()
		}

	case "help", "-h", "--help":
		usage()

	default:
		usage()
	}
}

// mustReadStdin slurps stdin if data is piped; returns empty string if user typed nothing.
func mustReadStdin() string {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return ""
	}
	var sb strings.Builder
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		if sb.Len() > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(sc.Text())
	}
	return sb.String()
}

// splitNonEmptyLines returns non-empty trimmed lines (useful for avalanche --in).
func splitNonEmptyLines(s string) []string {
	lines := []string{}
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// usage prints the top-level help with the ASCII banner.
func usage() {
	fmt.Println(AsciiBanner())
	fmt.Println(`cipherplay — classic cipher playground + animated demos

Usage:
  cipherplay encrypt   [--cipher caesar|vigenere] [--shift N] [--key KEY] [--text "…"] [--in file] [--out file]
  cipherplay decrypt   [--cipher caesar|vigenere] [--shift N] [--key KEY] [--text "…"] [--in file] [--out file]
  cipherplay crack     --cipher caesar [--text "…"] [--in file] [--auto] [--scores]
  cipherplay freq      [--text "…"] [--in file]

Visual demos:
  cipherplay demo caesar
  cipherplay demo freq            [--text "…"] [--file path | --in path]
  cipherplay demo avalanche       [--text1 "A"] [--text2 "B"] [--file1 f1] [--file2 f2] [--in path(two lines)]
  cipherplay demo vigenere-ic     [--text "…"] [--file path | --in path] [--maxk 12]
  cipherplay demo caesar-wheel    [--shift 3] [--word HELLO] [--delay 600]

Run 'cipherplay help' to see this again.`)
}

func demoUsage() {
	fmt.Println(`Usage:
  cipherplay demo caesar
  cipherplay demo freq         [--text "…"] [--file path | --in path]
  cipherplay demo avalanche    [--text1 "HELLO"] [--text2 "HELLo"] [--file1 f1] [--file2 f2] [--in path(two lines)]
  cipherplay demo vigenere-ic  [--text "CIPHERTEXT"] [--file path | --in path] [--maxk 12]
  cipherplay demo caesar-wheel [--shift 3] [--word HELLO] [--delay 600]`)
}
