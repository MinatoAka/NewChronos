package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// drawBox menggambar kotak dengan tinggi dan lebar pasti (termasuk border).
// Isi dipotong dan dipadding ANSI-aware supaya layout tidak pernah meleset.
func drawBox(title string, body []string, width, height int, border, titleStyle lipgloss.Style, ascii bool) string {
	if width < 4 {
		width = 4
	}
	if height < 3 {
		height = 3
	}
	innerW, innerH := width-2, height-2

	tl, tr, bl, br, hz, vt := "╭", "╮", "╰", "╯", "─", "│"
	if ascii {
		tl, tr, bl, br, hz, vt = "+", "+", "+", "+", "-", "|"
	}

	var top string
	if title != "" {
		tw := innerW - 3
		if tw < 1 {
			tw = 1
		}
		title = ansi.Truncate(title, tw, "…")
		fill := innerW - ansi.StringWidth(title) - 3
		if fill < 0 {
			fill = 0
		}
		top = tl + hz + " " + titleStyle.Render(title) + " " + strings.Repeat(hz, fill) + tr
	} else {
		top = tl + strings.Repeat(hz, innerW) + tr
	}

	var b strings.Builder
	b.WriteString(border.Render(top))
	b.WriteString("\n")

	usable := innerW - 2
	if usable < 1 {
		usable = innerW
	}
	tail := "…"
	if ascii {
		tail = ">"
	}
	vtStyled := border.Render(vt)
	padded := innerW-usable > 0
	for i := 0; i < innerH; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		// Satu scan lebar untuk baris yang muat; Truncate hanya
		// bila perlu (hasilnya identik dengan pola lama).
		lw := ansi.StringWidth(line)
		if lw > usable {
			line = ansi.Truncate(line, usable, tail)
			lw = ansi.StringWidth(line)
		}
		gap := usable - lw
		if gap < 0 {
			gap = 0
		}
		b.WriteString(vtStyled)
		if padded {
			b.WriteByte(' ')
		}
		b.WriteString(line)
		writeSpaces(&b, gap)
		if padded {
			b.WriteByte(' ')
		}
		b.WriteString(vtStyled)
		if i < innerH-1 {
			b.WriteString("\n")
		}
	}

	bottom := "\n" + border.Render(bl+strings.Repeat(hz, innerW)+br)
	b.WriteString(bottom)
	return b.String()
}

// center menempatkan blok (yang sudah punya border sendiri) di tengah area.
func center(block string, areaW, areaH int) string {
	lines := strings.Split(block, "\n")
	bw := 0
	for _, ln := range lines {
		if n := ansi.StringWidth(ln); n > bw {
			bw = n
		}
	}
	bh := len(lines)
	if bw > areaW {
		for i := range lines {
			lines[i] = ansi.Truncate(lines[i], areaW, "")
		}
		bw = areaW
	}
	if bh > areaH {
		lines = lines[:areaH]
		bh = areaH
	}
	left := (areaW - bw) / 2
	top := (areaH - bh) / 2
	pad := strings.Repeat(" ", left)

	var b strings.Builder
	for i := 0; i < top; i++ {
		b.WriteString(strings.Repeat(" ", areaW))
		b.WriteString("\n")
	}
	for i, ln := range lines {
		b.WriteString(pad)
		b.WriteString(ln)
		b.WriteString(strings.Repeat(" ", areaW-left-ansi.StringWidth(ln)))
		if i < len(lines)-1 || top+bh < areaH {
			b.WriteString("\n")
		}
	}
	for i := 0; i < areaH-(top+bh); i++ {
		b.WriteString(strings.Repeat(" ", areaW))
		if i < areaH-(top+bh)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}

// spaces adalah padding siap pakai untuk mengisi sisa lebar baris
// tanpa alokasi strings.Repeat per baris.
var spaces = strings.Repeat(" ", 256)

func writeSpaces(b *strings.Builder, n int) {
	for n > 0 {
		if n <= len(spaces) {
			b.WriteString(spaces[:n])
			return
		}
		b.WriteString(spaces)
		n -= len(spaces)
	}
}

func padRight(s string, width int) string {
	gap := width - ansi.StringWidth(s)
	if gap <= 0 {
		return s
	}
	if gap <= len(spaces) {
		return s + spaces[:gap]
	}
	return s + strings.Repeat(" ", gap)
}

// joinSideBySide menggabungkan dua blok multi-baris sejajar:
// baris kanan ditambah sesudah satu spasi dari baris kiri pada
// indeks yang sama. Semantik sama dengan Split+Join lama tanpa
// mengalokasikan slice baris.
func joinSideBySide(left, right string) string {
	if left == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(left) + len(right) + 8)
	l, r := left, right
	rDone := right == ""
	for i := 0; ; i++ {
		if i > 0 {
			b.WriteByte('\n')
		}
		ll, lrest, lok := strings.Cut(l, "\n")
		b.WriteString(ll)
		if !rDone {
			rl, rrest, rok := strings.Cut(r, "\n")
			b.WriteByte(' ')
			b.WriteString(rl)
			r = rrest
			if !rok {
				rDone = true
			}
		}
		l = lrest
		if !lok {
			break
		}
	}
	return b.String()
}
