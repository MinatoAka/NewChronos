// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
)

// profileNumber adalah tombol langsung untuk satu profil (1/2/3).
func profileNumber(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "2"
	case market.US:
		return "3"
	default:
		return "1"
	}
}

// parsePromptSymbol menafsirkan input form "Buka simbol" terhadap profil
// aktif. Ticker polos selalu mengikuti profil (Crypto→Indodax, IDX/US→
// Yahoo). Bentuk eksplisit dari profil lawan ditolak dengan arahan pindah
// profil, supaya isi tiap tab profil tidak pernah tercampur.
func parsePromptSymbol(profile market.Market, raw string) (market.Symbol, bool, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	explicit := market.Market("")
	switch {
	case market.LooksIDX(v):
		explicit = market.IDX
	case market.LooksUS(v):
		explicit = market.US
	case strings.Contains(v, "/") || strings.HasSuffix(v, market.QuoteUSDT) || strings.HasSuffix(v, market.QuoteIDR):
		explicit = market.Crypto
	}
	if explicit != "" {
		sym, err := market.ParseFor(explicit, v)
		if err == nil && profile != explicit {
			return sym, false, fmt.Errorf(
				"simbol %s bukan profil %s — pindah ke profil %s dulu (tombol %s / ctrl+x p)",
				sym.Canonical(), profileLabel(profile), profileLabel(explicit), profileNumber(explicit))
		}
		return sym, false, err
	}
	sym, err := market.ParseFor(profile, raw)
	return sym, err == nil, err
}

// showPrompt membuka prompt simbol sesudah menyegarkan daftar saran:
// tab profil aktif lebih dulu (dinamis dari sesi ini), lalu katalog
// bawaan per profil.
func (m *Model) showPrompt() tea.Cmd {
	m.refreshPromptSuggestions()
	return m.prompt.show()
}
func (m *Model) refreshPromptSuggestions() {
	if !m.prompt.suggest {
		return
	}
	seen := make(map[string]bool)
	var out []symbolSuggestion
	for _, t := range m.tabs {
		if t.sym.Market != m.profile {
			continue
		}
		tick := t.sym.Canonical()
		key := strings.ToUpper(tick)
		if seen[key] {
			continue
		}
		seen[key] = true
		item := symbolSuggestion{ticker: tick, name: suggestionName(m.profile, tick)}
		item.prepare()
		out = append(out, item)
	}
	for _, s := range symbolCatalog(m.profile) {
		key := strings.ToUpper(s.ticker)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	m.prompt.all = out
	m.prompt.refilterSuggestions()
}
func (m *Model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.prompt.hide()
		return m, nil
	case "up", "ctrl+k":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(-1)
		}
		return m, nil
	case "down", "ctrl+j":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(1)
		}
		return m, nil
	case "tab":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(1)
			return m, nil
		}
	case "shift+tab":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(-1)
			return m, nil
		}
	case "enter":
		// Hitung ulang dari isi terakhir: teks bisa diubah langsung
		// lewat SetValue, bukan hanya lewat ketikan. Pilihan panah
		// dipertahankan supaya enter membuka saran yang dipilih.
		m.prompt.refilterSuggestionsKeepCursor()
		raw := strings.TrimSpace(m.prompt.input.Value())
		if sug, ok := m.prompt.selectedSuggestion(); ok && m.prompt.suggest {
			raw = sug.ticker
		}
		m.prompt.hide()
		if raw == "" {
			return m, nil
		}
		sym, bare, err := parsePromptSymbol(m.profile, raw)
		if err != nil {
			return m, m.setFlash(err.Error(), true)
		}
		return m, m.openSymbolBare(sym, bare)
	}
	var cmd tea.Cmd
	m.prompt.input, cmd = m.prompt.input.Update(msg)
	m.prompt.refilterSuggestions()
	return m, cmd
}
func (m *Model) updateDaysPrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.daysPrompt.hide()
		return m, nil
	case "enter":
		raw := strings.TrimSpace(m.daysPrompt.input.Value())
		m.daysPrompt.hide()
		if raw == "" {
			return m, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return m, m.setFlash("chart days harus angka 10..365", true)
		}
		return m, m.setChartDays(n)
	}
	var cmd tea.Cmd
	m.daysPrompt.input, cmd = m.daysPrompt.input.Update(msg)
	return m, cmd
}
func (m *Model) updateThemePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+p":
		m.theme = m.themePick.original
		m.themePick.hide()
		return m, m.setFlash("tema dibatalkan", false)
	case "enter":
		it, ok := m.themePick.selected()
		m.themePick.hide()
		if !ok {
			return m, nil
		}
		m.theme = m.previewTheme(it.Name)
		m.addLog("tema: " + it.Label)
		if m.persistEnabled() {
			cfg := &config.Config{Theme: it.Name}
			if err := cfg.Save(m.configPath); err != nil {
				m.addLog("tema tidak disimpan: " + err.Error())
			}
		}
		return m, m.setFlash("tema: "+it.Label, false)
	case "up", "ctrl+k":
		m.themePick.move(-1)
		m.previewSelectedTheme()
		return m, nil
	case "down", "ctrl+j":
		m.themePick.move(1)
		m.previewSelectedTheme()
		return m, nil
	case "tab":
		m.themePick.move(1)
		m.previewSelectedTheme()
		return m, nil
	case "shift+tab":
		m.themePick.move(-1)
		m.previewSelectedTheme()
		return m, nil
	}
	var cmd tea.Cmd
	m.themePick.input, cmd = m.themePick.input.Update(msg)
	m.themePick.refilter()
	m.previewSelectedTheme()
	return m, cmd
}
func (m *Model) previewSelectedTheme() {
	if it, ok := m.themePick.selected(); ok {
		m.theme = m.previewTheme(it.Name)
	}
}
func (m *Model) previewTheme(name string) Theme {
	return NewTheme(name, m.noColor, m.ascii)
}
