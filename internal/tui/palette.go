package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type paletteItem struct {
	id    string
	label string
	hint  string
}

func paletteItems() []paletteItem {
	return []paletteItem{
		{"open", "Buka simbol…", "^X n"},
		{"close", "Tutup tab", "^X w"},
		{"next", "Tab berikutnya", "tab"},
		{"prev", "Tab sebelumnya", "shift+tab"},
		{"refresh", "Refresh laporan", "^X r"},
		{"sidebar", "Toggle sidebar", "^X b"},
		{"cache", "Lihat cache", "^X c"},
		{"export", "Ekspor JSON", "^X e"},
		{"export_csv", "Ekspor CSV", "^X E"},
		{"theme", "Ganti tema", ""},
		{"help", "Bantuan", "?"},
		{"quit", "Keluar", "^X q"},
	}
}

type palette struct {
	open     bool
	input    textinput.Model
	all      []paletteItem
	filtered []paletteItem
	cursor   int
}

func newPalette() palette {
	in := textinput.New()
	in.Placeholder = "cari perintah…"
	in.Prompt = "› "
	in.CharLimit = 40
	in.Width = 30
	p := palette{all: paletteItems()}
	p.input = in
	p.refilter()
	return p
}

// show membuka palette dengan filter kosong.
func (p *palette) show() tea.Cmd {
	p.open = true
	p.input.SetValue("")
	p.cursor = 0
	p.input.Focus()
	p.refilter()
	return textinput.Blink
}

func (p *palette) hide() {
	p.open = false
	p.input.Blur()
}

func (p *palette) refilter() {
	q := strings.ToLower(strings.TrimSpace(p.input.Value()))
	p.filtered = p.filtered[:0]
	for _, it := range p.all {
		if q == "" || strings.Contains(strings.ToLower(it.label), q) || strings.Contains(strings.ToLower(it.hint), q) {
			p.filtered = append(p.filtered, it)
		}
	}
	if p.cursor >= len(p.filtered) {
		p.cursor = len(p.filtered) - 1
	}
	if p.cursor < 0 {
		p.cursor = 0
	}
}

func (p *palette) move(delta int) {
	if len(p.filtered) == 0 {
		return
	}
	p.cursor = (p.cursor + delta + len(p.filtered)) % len(p.filtered)
}

func (p *palette) selected() (paletteItem, bool) {
	if p.cursor < 0 || p.cursor >= len(p.filtered) {
		return paletteItem{}, false
	}
	return p.filtered[p.cursor], true
}

func (p *palette) view(t Theme, areaW, areaH int) string {
	inner := areaW - 10
	if inner > 52 {
		inner = 52
	}
	if inner < 24 {
		inner = 24
	}
	p.input.Width = inner - 4

	lines := []string{p.input.View(), ""}
	if len(p.filtered) == 0 {
		lines = append(lines, t.Muted.Render("  tidak ada perintah cocok"))
	}

	const window = 8
	start := 0
	if p.cursor >= window {
		start = p.cursor - window + 1
	}
	end := start + window
	if end > len(p.filtered) {
		end = len(p.filtered)
	}
	for i := start; i < end; i++ {
		it := p.filtered[i]
		mark := "  "
		style := t.Text
		if i == p.cursor {
			mark = t.Accent.Render("▸ ")
			style = t.Accent.Bold(true)
		}
		if t.ASCII && i == p.cursor {
			mark = t.Accent.Render("> ")
		}
		label := style.Render(it.label)
		hint := ""
		if it.hint != "" {
			hint = t.Muted.Render(it.hint)
		}
		gap := inner - 4 - len(it.label) - len(it.hint) - 2
		if gap < 1 {
			gap = 1
		}
		lines = append(lines, mark+label+strings.Repeat(" ", gap)+hint)
	}
	if len(p.filtered) > 0 {
		lines = append(lines, "", t.Muted.Render("  ↑↓ pilih · enter jalankan · esc tutup"))
	}

	return drawBox("command palette", lines, inner+2, len(lines)+2, t.BorderFocus, t.Accent.Bold(true), t.ASCII)
}

// promptState dipakai untuk input teks satu baris (buka simbol).
type promptState struct {
	open  bool
	label string
	input textinput.Model
}

func newPrompt() promptState {
	in := textinput.New()
	in.Placeholder = "BTC, eth/idr, sol"
	in.Prompt = "› "
	in.CharLimit = 24
	in.Width = 30
	return promptState{label: "Buka simbol", input: in}
}

func (p *promptState) show() tea.Cmd {
	p.open = true
	p.input.SetValue("")
	p.input.Focus()
	return textinput.Blink
}

func (p *promptState) hide() {
	p.open = false
	p.input.Blur()
}

func (p *promptState) view(t Theme, areaW, areaH int) string {
	inner := areaW - 10
	if inner > 52 {
		inner = 52
	}
	if inner < 24 {
		inner = 24
	}
	p.input.Width = inner - 4

	lines := []string{
		t.Muted.Render("Simbol kripto IDR. Contoh: BTC, eth/idr, SOLIDR"),
		"",
		p.input.View(),
		t.Muted.Render("enter buka · esc batal"),
	}
	return drawBox(p.label, lines, inner+2, len(lines)+2, t.BorderFocus, t.Accent.Bold(true), t.ASCII)
}
