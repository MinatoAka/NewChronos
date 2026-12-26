// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"strings"

	"github.com/MinatoAka/NewChronos/internal/version"
)

func (m *Model) helpView(areaW, areaH int) string {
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

	inner := areaW - 10
	if inner > 66 {
		inner = 66
	}
	if inner < 30 {
		inner = 30
	}

	var lines []string
	for gi, g := range groups {
		if gi > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, m.theme.Accent.Bold(true).Render(g.title))
		for _, row := range g.rows {
			key := m.theme.Text.Render(row[0])
			gap := 18 - len(row[0])
			if gap < 2 {
				gap = 2
			}
			lines = append(lines, "  "+key+strings.Repeat(" ", gap)+m.theme.Muted.Render(row[1]))
		}
	}
	lines = append(lines, "", m.theme.Muted.Render("v"+version.Version+" · data Indodax/Yahoo · esc untuk menutup"))

	maxH := areaH - 4
	if maxH < 6 {
		maxH = 6
	}
	if len(lines) > maxH {
		lines = lines[:maxH]
	}
	return drawBox("bantuan", lines, inner+2, len(lines)+2, m.theme.BorderFocus, m.theme.Accent.Bold(true), m.theme.ASCII)
}
