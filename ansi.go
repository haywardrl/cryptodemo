package main

/*
ANSI helpers for simple terminal animations and styling.
These sequences work in most POSIX terminals (macOS/Linux; Windows Terminal also OK).
*/

import "fmt"

const (
	ansiClear   = "\033[2J"
	ansiHome    = "\033[H"
	ansiHide    = "\033[?25l"
	ansiShow    = "\033[?25h"
	ansiReset   = "\033[0m"
	ansiDim     = "\033[2m"
	ansiBold    = "\033[1m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiBlue    = "\033[34m"
	ansiCyan    = "\033[36m"
	ansiMagenta = "\033[35m"
	ansiGray    = "\033[90m"
)

func mv(row, col int) string { return fmt.Sprintf("\033[%d;%dH", row, col) }

// AsciiBanner returns a small ASCII art title block.
func AsciiBanner() string {
	return `  ____ _       __           ____  _                      
 / ___(_)_ __ / _| ___ _ __|  _ \| | __ _ _   _  ___ _ __
| |   | | '__| |_ / _ \ '__| |_) | |/ _` + "`" + ` | | | |/ _ \ '__|
| |___| | |  |  _|  __/ |  |  __/| | (_| | |_| |  __/ |   
 \____|_|_|  |_|  \___|_|  |_|   |_|\__,_|\__, |\___|_|   
                                          |___/           `
}
