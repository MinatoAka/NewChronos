// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (o Options) heading(text string, w int) []string {
	return o.wrapStyled(text, w, o.Styles.Accent)
}
func (o Options) wrapStyled(text string, w int, style lipgloss.Style) []string {
	lines := wrapText(text, w)
	if !o.Styles.Enabled {
		return lines
	}
	for i := range lines {
		lines[i] = style.Render(lines[i])
	}
	return lines
}
func label(name string, o Options) string {
	return o.st(o.Styles.Title, name+" ")
}

// pack menyusun chunk ke baris selebar w dengan indent untuk baris lanjutan.
func pack(prefix string, chunks []string, w int) []string {
	if len(chunks) == 0 {
		return nil
	}
	indent := strings.Repeat(" ", lipgloss.Width(prefix))
	line := prefix
	lineW := lipgloss.Width(prefix)
	var out []string
	for _, c := range chunks {
		cw := lipgloss.Width(c)
		if lineW > len(indent) && lineW+3+cw > w {
			out = append(out, line)
			line = indent + c
			lineW = len(indent) + cw
			continue
		}
		if lineW > len(indent) {
			line += "   "
			lineW += 3
		}
		line += c
		lineW += cw
	}
	return append(out, line)
}
func wrapText(s string, width int) []string {
	if width < 8 {
		width = 8
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var out []string
	line := words[0]
	for _, wd := range words[1:] {
		if len(line)+1+len(wd) > width {
			out = append(out, line)
			line = wd
			continue
		}
		line += " " + wd
	}
	return append(out, line)
}
func wrapParts(parts []string, width int, style lipgloss.Style, enabled bool) []string {
	lines := wrapPartsPlain(parts, width, " · ")
	if enabled {
		for i := range lines {
			lines[i] = style.Render(lines[i])
		}
	}
	return lines
}
func wrapPartsPlain(parts []string, width int, sep string) []string {
	var lines []string
	cur := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		if cur == "" {
			cur = p
			continue
		}
		if len(cur)+len(sep)+len(p) > width {
			lines = append(lines, cur)
			cur = p
			continue
		}
		cur += sep + p
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}
func padLeft(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return strings.Repeat(" ", gap) + s
}
func padRight(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func ifElse[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
