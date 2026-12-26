// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// seedProfile mengisi profil lain pada kunjungan pertama (atau setelah
// kosong), lalu memuatnya. Sumbernya daftar tersimpan profil itu di
// config (profileSymbols); bawaan kode hanya dipakai kalau profil itu
// belum pernah punya daftar. Profil yang sudah ada tabnya tidak disentuh.
func (m *Model) seedProfile(mkt market.Market) tea.Cmd {
	for _, t := range m.tabs {
		if t.sym.Market == mkt {
			return nil
		}
	}
	raws := m.profileSymbols[mkt]
	if len(raws) == 0 {
		raws = market.DefaultSymbols(mkt)
	}
	var cmds []tea.Cmd
	var seeded []string
	for _, raw := range raws {
		sym, err := market.ParseFor(mkt, raw)
		if err != nil || sym.Market != mkt {
			continue
		}
		seeded = append(seeded, sym.Canonical())
		m.tabs = append(m.tabs, m.newTab(sym))
		if m.loader != nil {
			if cmd := m.loadTab(len(m.tabs)-1, false); cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
	}
	if len(seeded) > 0 {
		if m.profileSymbols == nil {
			m.profileSymbols = make(map[market.Market][]string)
		}
		m.profileSymbols[mkt] = seeded
	}
	return tea.Batch(cmds...)
}

// switchProfile pindah ke tab profil lain: hanya simbol pasar itu yang
// tampil, dan prompt berikutnya mengikuti jalurnya (Indodax/Yahoo).
func (m *Model) switchProfile(mkt market.Market) tea.Cmd {
	if mkt != market.Crypto && mkt != market.IDX && mkt != market.US {
		return nil
	}
	if mkt == m.profile {
		return m.setFlash("profil "+profileLabel(mkt)+" sudah aktif", false)
	}
	if m.lastActiveNative == nil {
		m.lastActiveNative = make(map[market.Market]string)
	}
	if t := m.activeTab(); t != nil {
		m.lastActiveNative[m.profile] = t.sym.Native
	}
	m.profile = mkt
	m.prompt = newPrompt(mkt)

	var cmds []tea.Cmd
	if cmd := m.seedProfile(mkt); cmd != nil {
		cmds = append(cmds, cmd)
	}
	idxs := m.profileTabs()
	m.active = 0
	if len(idxs) > 0 {
		m.active = idxs[0]
		if want := m.lastActiveNative[mkt]; want != "" {
			for _, i := range idxs {
				if m.tabs[i].sym.Native == want {
					m.active = i
					break
				}
			}
		}
	}
	m.focus = focusReport
	m.addLog("profil " + profileLabel(mkt))
	jalur := "Indodax"
	switch mkt {
	case market.IDX:
		jalur = "Yahoo IDX"
	case market.US:
		jalur = "Yahoo universal"
	}
	cmds = append(cmds, m.setFlash("profil "+profileLabel(mkt)+" · jalur "+jalur, false))
	return tea.Batch(cmds...)
}
func (m *Model) openSymbol(sym market.Symbol) tea.Cmd {
	return m.openSymbolBare(sym, false)
}
func (m *Model) openSymbolBare(sym market.Symbol, bare bool) tea.Cmd {
	if sym.Market != m.profile {
		return m.setFlash(fmt.Sprintf(
			"simbol %s bukan profil %s — pindah ke profil %s dulu (tombol %s)",
			sym.Canonical(), profileLabel(m.profile), profileLabel(sym.Market), profileNumber(sym.Market)), true)
	}
	for i := range m.tabs {
		if m.tabs[i].sym.Native == sym.Native {
			m.tabs[i].bare = m.tabs[i].bare || bare
			m.active = i
			m.focus = focusReport
			return m.setFlash("tab "+sym.String()+" sudah terbuka", false)
		}
	}
	t := m.newTab(sym)
	t.bare = bare
	m.tabs = append(m.tabs, t)
	m.active = len(m.tabs) - 1
	m.focus = focusReport
	m.addLog("buka " + sym.String())
	m.syncProfileSymbols(sym.Market)
	if m.persistEnabled() {
		// Simpan ke daftar profilnya sendiri, profil mana pun itu:
		// Crypto ke profiles.crypto, IDX ke profiles.stock, US ke
		// profiles.us di config.json.
		if err := config.MergeSymbolsFor(m.configPath, sym.Market, m.tabSymbolsFor(sym.Market)); err != nil {
			m.addLog("simbol tidak disimpan: " + err.Error())
		}
	} else if m.configPath != "" {
		m.addLog("simbol tidak disimpan: NoPersist aktif")
	}

	flash := "tab " + sym.String() + " (dummy)"
	if m.loader != nil {
		flash = "memuat " + sym.String()
	}
	cmds := []tea.Cmd{m.setFlash(flash, false)}
	if m.loader != nil {
		cmds = append(cmds, m.loadTab(m.active, false))
	}
	return tea.Batch(cmds...)
}
func (m *Model) closeTab() tea.Cmd {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	if m.profileTabCount() <= 1 {
		return m.setFlash("tab terakhir di profil "+profileLabel(m.profile)+" tidak bisa ditutup", true)
	}
	closed := t.sym
	name := closed.String()
	// Posisi tab dalam profil menentukan pengganti aktif setelah ditutup.
	pos := 0
	for i, idx := range m.profileTabs() {
		if idx == m.active {
			pos = i
			break
		}
	}
	if t.cancel != nil {
		t.cancel()
	}
	m.tabs = append(m.tabs[:m.active], m.tabs[m.active+1:]...)
	idxs := m.profileTabs()
	if len(idxs) > 0 {
		if pos >= len(idxs) {
			pos = len(idxs) - 1
		}
		m.active = idxs[pos]
	}
	m.addLog("tutup " + name)
	m.syncProfileSymbols(closed.Market)
	if m.persistEnabled() {
		if err := config.RemoveSymbolFor(m.configPath, closed.Market, closed.Canonical()); err != nil {
			m.addLog("simbol tidak dihapus dari config: " + err.Error())
		}
	}
	return m.setFlash("tab "+name+" ditutup", false)
}

// moveActiveTabToOppositeProfile memindahkan tab aktif yang gagal dimuat
// dari ticker polos ke profil lawannya: tab gagal di profil ini dibuang
// (simbol keliru yang terlanjur tersimpan dibersihkan dari config), lalu
// profil diganti dan simbol yang sama dibuka di jalur pasar lawan
// (BBCA/IDR yang tidak ada di Indodax menjadi BBCA.JK di Yahoo).
func (m *Model) moveActiveTabToOppositeProfile() tea.Cmd {
	t := m.activeTab()
	alt, ok := oppositeRetryCandidate(t)
	if t == nil || !ok {
		return nil
	}
	old := t.sym
	if t.cancel != nil {
		t.cancel()
	}
	m.tabs = append(m.tabs[:m.active], m.tabs[m.active+1:]...)
	m.syncProfileSymbols(old.Market)
	if m.persistEnabled() {
		if err := config.RemoveSymbolFor(m.configPath, old.Market, old.Canonical()); err != nil {
			m.addLog("simbol lama tidak dihapus dari config: " + err.Error())
		}
	}
	m.addLog("pindah ke profil " + profileLabel(alt.Market) + ": " + alt.Canonical())
	cmdSwitch := m.switchProfile(alt.Market)
	cmdOpen := m.openSymbol(alt)
	return tea.Batch(cmdSwitch, cmdOpen)
}
func (m *Model) cycleTab(delta int) {
	idxs := m.profileTabs()
	if len(idxs) == 0 {
		return
	}
	pos := 0
	for i, idx := range idxs {
		if idx == m.active {
			pos = i
			break
		}
	}
	pos = (pos + delta + len(idxs)) % len(idxs)
	m.active = idxs[pos]
}
func (m *Model) refresh() tea.Cmd {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	t.scroll = 0
	m.addLog("refresh " + t.sym.String())
	if m.loader == nil {
		t.rep = report.Dummy(t.sym, m.now())
		t.repGen++
		t.rep.CacheAge = 0
		return m.setFlash("laporan "+t.sym.String()+" diperbarui (dummy)", false)
	}
	// Tanpa flash: status bar menampilkan spinner selama fetch berlangsung.
	return m.loadTab(m.active, true)
}
func (m *Model) exportJSON() tea.Cmd {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	if !t.ready {
		return m.setFlash("belum ada data untuk diekspor", true)
	}
	b, err := json.MarshalIndent(t.rep, "", "  ")
	if err == nil {
		name := "newchronos_" + strings.ToLower(t.sym.Code) + ".json"
		err = os.WriteFile(name, append(b, '\n'), 0o644)
		if err == nil {
			m.addLog("ekspor " + name)
			return m.setFlash("JSON ditulis: "+name, false)
		}
	}
	return m.setFlash("gagal ekspor: "+err.Error(), true)
}
func (m *Model) exportCSV() tea.Cmd {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	if !t.ready {
		return m.setFlash("belum ada data untuk diekspor", true)
	}
	csvText := render.CSV(t.rep)
	if csvText == "" {
		return m.setFlash("ekspor CSV kosong", true)
	}
	name := "newchronos_" + strings.ToLower(t.sym.Code) + ".csv"
	err := os.WriteFile(name, []byte(csvText), 0o644)
	if err == nil {
		m.addLog("ekspor " + name)
		return m.setFlash("CSV ditulis: "+name, false)
	}
	return m.setFlash("gagal ekspor CSV: "+err.Error(), true)
}
func (m *Model) setFlash(s string, isErr bool) tea.Cmd {
	m.flash = s
	m.flashErr = isErr
	m.flashSeq++
	seq := m.flashSeq
	return tea.Tick(flashTimeout, func(time.Time) tea.Msg { return flashExpireMsg{seq} })
}
func (m *Model) addLog(s string) {
	m.log = append(m.log, s)
	if len(m.log) > maxLog {
		m.log = m.log[len(m.log)-maxLog:]
	}
}

// tabSymbolsFor mengembalikan simbol tab satu pasar dalam bentuk
// kanonik (BTC/IDR untuk kripto, BBCA.JK untuk saham IDX), dipakai
// untuk menyimpan daftar simbol profil itu ke config.json.
func (m *Model) tabSymbolsFor(mkt market.Market) []string {
	out := make([]string, 0, len(m.tabs))
	for _, t := range m.tabs {
		if t.sym.Market == mkt {
			out = append(out, t.sym.Canonical())
		}
	}
	return out
}
func (m *Model) tabSymbols() []string { return m.tabSymbolsFor(m.market) }

// syncProfileSymbols menyelaraskan ingatan daftar tersimpan satu profil
// dengan tab yang ada sekarang, supaya seed profil itu tidak memakai
// daftar basi setelah tab dibuka/ditutup/dipindah.
func (m *Model) syncProfileSymbols(mkt market.Market) {
	if m.profileSymbols == nil {
		m.profileSymbols = make(map[market.Market][]string)
	}
	if syms := m.tabSymbolsFor(mkt); len(syms) > 0 {
		m.profileSymbols[mkt] = syms
	} else {
		delete(m.profileSymbols, mkt)
	}
}
func (m *Model) activeTab() *tab {
	if len(m.tabs) == 0 {
		return nil
	}
	if m.active < 0 || m.active >= len(m.tabs) {
		m.active = 0
	}
	// Jaga invarian profil: tab aktif selalu milik profil yang tampil.
	if m.tabs[m.active].sym.Market != m.profile {
		for i := range m.tabs {
			if m.tabs[i].sym.Market == m.profile {
				m.active = i
				break
			}
		}
	}
	return &m.tabs[m.active]
}
