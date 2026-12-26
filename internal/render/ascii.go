// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import "strings"

// asciiFold mengganti sisa karakter non-ASCII supaya mode --ascii benar-benar
// aman di terminal/font terbatas.
func asciiFold(lines []string) []string {
	for i := range lines {
		lines[i] = ASCIIString(lines[i])
	}
	return lines
}

var asciiReplacer = strings.NewReplacer(
	"·", "-", "μ", "avg", "•", "-", "▸", ">", "◆", "*",
	"█", "#", "─", "-", "┼", "+", "↑", "^", "↓", "v",
	"—", "-", "–", "-", "≥", ">=", "…", "...", "×", "x",
	"⚠", "!", "←", "<", "→", ">", "│", "|", "╭", "+", "╮", "+",
	"╰", "+", "╯", "+", "›", ">", "●", "*", "└", "+", "┘", "+", "┤", "+",
)

// ASCIIString mengganti karakter dekoratif non-ASCII menjadi padanan ASCII.
// Escape ANSI tidak tersentuh karena semuanya ASCII.
func ASCIIString(s string) string { return asciiReplacer.Replace(s) }
