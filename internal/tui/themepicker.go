package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// themePicker adalah daftar tema dengan preview langsung. Esc mengembalikan
// tema awal; enter mempertahankan pilihan.
type themePicker struct {
	open     bool
	input    textinput.Model
	all      []ThemeInfo
	filtered []ThemeInfo
	cursor   int
	original Theme
}

func newThemePicker() themePicker {
	in := textinput.New()
	in.Placeholder = "cari tema…"
	in.Prompt = "› "
	in.CharLimit = 32
	in.Width = 30
	p := themePicker{all: Themes()}
	p.input = in
	p.refilter()
	return p
}

func (p *themePicker) show(original Theme) tea.Cmd {
	p.open = true
	p.original = original
	p.input.SetValue("")
	p.input.Focus()
	p.cursor = 0
	p.refilter()
	for i, it := range p.filtered {
		if it.Name == original.Name {
			p.cursor = i
			break
		}
	}
	return textinput.Blink
}

func (p *themePicker) hide() {
	p.open = false
	p.input.Blur()
}

func (p *themePicker) refilter() {
	q := strings.ToLower(strings.TrimSpace(p.input.Value()))
	p.filtered = p.filtered[:0]
	for _, it := range p.all {
		if q == "" || strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.Label), q) {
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

func (p *themePicker) move(delta int) {
	if len(p.filtered) == 0 {
		return
	}
	p.cursor = (p.cursor + delta + len(p.filtered)) % len(p.filtered)
}

func (p *themePicker) selected() (ThemeInfo, bool) {
	if p.cursor < 0 || p.cursor >= len(p.filtered) {
		return ThemeInfo{}, false
	}
	return p.filtered[p.cursor], true
}

func (p *themePicker) view(t Theme, areaW, areaH int) string {
	inner := areaW - 10
	if inner > 56 {
		inner = 56
	}
	if inner < 28 {
		inner = 28
	}
	p.input.Width = inner - 4

	lines := []string{p.input.View(), ""}
	if len(p.filtered) == 0 {
		lines = append(lines, t.Muted.Render("  tidak ada tema cocok"))
	}
	for i, it := range p.filtered {
		mark := "  "
		style := t.Text
		if i == p.cursor {
			mark = t.Accent.Render("▸ ")
			style = t.Accent.Bold(true)
		}
		if t.ASCII && i == p.cursor {
			mark = t.Accent.Render("> ")
		}
		tag := "dark"
		switch {
		case it.Mono:
			tag = "mono"
		case !it.Dark:
			tag = "light"
		}
		if i == p.cursor {
			tag += " · enter"
		}
		label := style.Render(it.Label)
		gap := inner - 4 - len(it.Label) - len(tag) - 2
		if gap < 1 {
			gap = 1
		}
		lines = append(lines, mark+label+strings.Repeat(" ", gap)+t.Muted.Render(tag))
	}
	lines = append(lines, "", t.Muted.Render("  ↑↓ preview · enter terapkan · esc batal"))

	maxH := areaH - 2
	if maxH < 6 {
		maxH = 6
	}
	if len(lines) > maxH {
		lines = lines[:maxH]
	}
	return drawBox("tema", lines, inner+2, len(lines)+2, t.BorderFocus, t.Accent.Bold(true), t.ASCII)
}
