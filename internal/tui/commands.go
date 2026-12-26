// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
)

func (m *Model) runCommand(id string) tea.Cmd {
	switch id {
	case "quit":
		return tea.Quit
	case "open":
		return m.showPrompt()
	case "close":
		return m.closeTab()
	case "next":
		m.cycleTab(1)
	case "prev":
		m.cycleTab(-1)
	case "profile_crypto":
		return m.switchProfile(market.Crypto)
	case "profile_stock":
		return m.switchProfile(market.IDX)
	case "profile_us":
		return m.switchProfile(market.US)
	case "profile":
		return m.switchProfile(nextProfile(m.profile))
	case "refresh":
		return m.refresh()
	case "sidebar":
		m.sidebar = !m.sidebar
		m.addLog("sidebar " + onOff(m.sidebar))
	case "cache":
		return m.setFlash(m.cacheInfo(), false)
	case "export":
		return m.exportJSON()
	case "export_csv":
		return m.exportCSV()
	case "chartdays":
		m.daysPrompt.description = fmt.Sprintf(
			"Jumlah candle grafik (10–365). Sekarang %d.", m.chartDays)
		return m.daysPrompt.show()
	case "theme":
		return m.themePick.show(m.theme)
	case "saweria":
		return openSaweriaCmd()
	case "help":
		m.help = true
	}
	return nil
}

// chartDaysProfileName adalah profil config tempat chart days disimpan:
// profil sesi (--market/config) bila profil aktifnya sama, selain itu profil
// bawaan profil yang sedang dilihat.
func (m *Model) chartDaysProfileName() string {
	if m.profile == m.market && m.profileName != "" {
		return m.profileName
	}
	return defaultProfileName(m.profile)
}
func (m *Model) setChartDays(n int) tea.Cmd {
	if n < 10 || n > 365 {
		return m.setFlash("chart days harus 10..365", true)
	}
	m.chartDays = n

	var cmds []tea.Cmd
	if s, ok := m.loader.(ChartDaysSetter); ok {
		s.SetChartDays(n)
		// Muat ulang semua tab tanpa paksa fetch: cache segar dipakai ulang,
		// jadi biayanya hanya hitung ulang indikator dan grafik.
		for i := range m.tabs {
			if c := m.loadTab(i, false); c != nil {
				cmds = append(cmds, c)
			}
		}
	}
	if m.persistEnabled() {
		if err := config.SetChartDays(m.configPath, m.chartDaysProfileName(), n); err != nil {
			m.addLog("chart days tidak disimpan: " + err.Error())
		}
	}
	m.addLog(fmt.Sprintf("chart days: %d", n))
	cmds = append(cmds, m.setFlash(fmt.Sprintf("chart %d candle", n), false))
	return tea.Batch(cmds...)
}
