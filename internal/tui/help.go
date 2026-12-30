package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/version"
)

func helpInnerWidth(areaW int) int {
	inner := areaW - 10
	if inner > 66 {
		inner = 66
	}
	if inner < 30 {
		inner = 30
	}
	return inner
}

// helpMaxRows adalah jumlah baris isi maksimum yang muat di overlay
// tanpa melewati tinggi area (termasuk border atas/bawah).
func helpMaxRows(areaH int) int {
	rows := areaH - 2
	if rows < 1 {
		rows = 1
	}
	return rows
}

func (m *Model) helpLines(inner int) []string {
	type group struct {
		title string
		rows  [][2]string
	}
	groups := []group{
		{"Navigasi", [][2]string{
			{m.keys.Primary("palette"), "command palette"},
			{m.keys.Primary("help"), "tampilkan / tutup bantuan"},
			{m.keys.Primary("next_tab") + " / " + m.keys.Primary("prev_tab"), "tab simbol berikutnya / sebelumnya (di profil aktif)"},
			{m.keys.Primary("profile_crypto") + " / " + m.keys.Primary("profile_stock") + " / " + m.keys.Primary("profile_us"), "pindah profil Crypto / IDX / US"},
			{"j / k", "scroll satu baris"},
			{"pgup / pgdn", "scroll satu layar"},
			{"g / G", "ke atas / ke bawah"},
			{"esc", "tutup overlay / kembali ke laporan"},
			{m.keys.Primary("quit"), "keluar"},
		}},
		{"Leader (" + m.keys.Primary("leader") + ")", [][2]string{
			{m.keys.Primary("open"), "buka simbol (tab baru)"},
			{m.keys.Primary("close"), "tutup tab aktif"},
			{m.keys.Primary("profile"), "pindah profil (toggle)"},
			{m.keys.Primary("sidebar"), "toggle sidebar"},
			{m.keys.Primary("refresh"), "refresh laporan"},
			{m.keys.Primary("cache"), "lihat status cache"},
			{m.keys.Primary("export"), "ekspor laporan aktif ke JSON"},
			{m.keys.Primary("focus_left") + " / " + m.keys.Primary("focus_right"), "fokus pane laporan / sidebar"},
			{m.keys.Primary("quit"), "keluar"},
		}},
		{"Tampilan", [][2]string{
			{"ctrl+p → tema", "pilih tema (preview langsung)"},
			{"ctrl+p → chart days", "jumlah candle grafik (10–365)"},
			{"ctrl+p → supported", "buka Saweria di browser (traktir kopi)"},
			{"--theme NAMA", "tema awal; lihat --list-themes"},
			{"--plain / --json", "mode non-TUI"},
			{"--no-color", "monokrom"},
			{"--ascii", "border dan chart ASCII"},
			{"--mouse", "aktifkan scroll roda mouse"},
		}},
	}

	keyW := 0
	for _, g := range groups {
		for _, row := range g.rows {
			if w := ansi.StringWidth(row[0]); w > keyW {
				keyW = w
			}
		}
	}
	if max := inner - 4; keyW > max {
		keyW = max
	}
	if keyW < 2 {
		keyW = 2
	}
	descW := inner - 2 - keyW - 2

	var lines []string
	for gi, g := range groups {
		if gi > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, m.theme.Accent.Bold(true).Render(g.title))
		for _, row := range g.rows {
			key := row[0]
			if ansi.StringWidth(key) > keyW {
				key = ansi.Truncate(key, keyW, "…")
			}
			keyStyled := m.theme.Text.Render(key)
			if descW < 12 {
				// Layar sempit: key dan deskripsi ditumpuk supaya
				// deskripsi tidak terpotong.
				lines = append(lines, "  "+keyStyled)
				for _, part := range strings.Split(ansi.Wordwrap(row[1], inner-4, ""), "\n") {
					lines = append(lines, "    "+m.theme.Muted.Render(part))
				}
				continue
			}
			parts := strings.Split(ansi.Wordwrap(row[1], descW, ""), "\n")
			if len(parts) == 0 {
				parts = []string{""}
			}
			pad := keyW - ansi.StringWidth(key)
			lines = append(lines, "  "+keyStyled+strings.Repeat(" ", pad+2)+m.theme.Muted.Render(parts[0]))
			for _, part := range parts[1:] {
				lines = append(lines, "  "+strings.Repeat(" ", keyW+2)+m.theme.Muted.Render(part))
			}
		}
	}
	lines = append(lines, "",
		m.theme.Muted.Render("v"+version.Version+" · data Indodax/Yahoo"),
		m.theme.Muted.Render("j/k scroll · esc tutup"),
	)
	return lines
}

func (m *Model) helpMaxScroll() int {
	w, h := m.termsize()
	bodyH := h - 2
	if bodyH < 4 {
		bodyH = 4
	}
	lines := m.helpLines(helpInnerWidth(w))
	maxScroll := len(lines) - helpMaxRows(bodyH)
	if maxScroll < 0 {
		maxScroll = 0
	}
	return maxScroll
}

func (m *Model) helpPageSize() int {
	_, h := m.termsize()
	bodyH := h - 2
	if bodyH < 4 {
		bodyH = 4
	}
	page := helpMaxRows(bodyH) - 1
	if page < 1 {
		page = 1
	}
	return page
}

func (m *Model) helpScrollBy(delta int) {
	m.helpScroll = clampInt(m.helpScroll+delta, 0, m.helpMaxScroll())
}

func (m *Model) helpView(areaW, areaH int) string {
	inner := helpInnerWidth(areaW)
	lines := m.helpLines(inner)
	maxRows := helpMaxRows(areaH)
	maxScroll := len(lines) - maxRows
	if maxScroll < 0 {
		maxScroll = 0
	}
	m.helpScroll = clampInt(m.helpScroll, 0, maxScroll)
	end := m.helpScroll + maxRows
	if end > len(lines) {
		end = len(lines)
	}
	visible := lines[m.helpScroll:end]
	title := "bantuan"
	if maxScroll > 0 {
		title = fmt.Sprintf("bantuan · %d–%d/%d", m.helpScroll+1, end, len(lines))
	}
	return drawBox(title, visible, inner+4, len(visible)+2, m.theme.BorderFocus, m.theme.Accent.Bold(true), m.theme.ASCII)
}
