package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/keymap"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/version"
)

var fixed = time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

func newTest(width, height int) *Model {
	m := New(Options{NoColor: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func runes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestViewHasExactHeight(t *testing.T) {
	for _, tc := range []struct{ w, h int }{
		{20, 8}, {40, 12}, {60, 20}, {80, 24}, {100, 30}, {160, 48},
	} {
		m := newTest(tc.w, tc.h)
		view := m.View()
		if got := strings.Count(view, "\n") + 1; got != tc.h {
			t.Errorf("%dx%d: View punya %d baris, mau %d", tc.w, tc.h, got, tc.h)
		}
	}
}

func TestPaletteOpenClose(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	if !m.pal.open {
		t.Fatal("ctrl+p harus membuka palette")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.pal.open {
		t.Fatal("esc harus menutup palette")
	}
}

func TestPaletteFilterAndRun(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	for _, r := range "bantuan" {
		m.Update(runes(string(r)))
	}
	if len(m.pal.filtered) != 1 || m.pal.filtered[0].id != "help" {
		t.Fatalf("filter bantuan = %+v", m.pal.filtered)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.help || m.pal.open {
		t.Errorf("enter harus menjalankan help dan menutup palette (help=%v open=%v)", m.help, m.pal.open)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.help {
		t.Error("esc harus menutup bantuan")
	}
}

func TestLeaderCloseTab(t *testing.T) {
	m := newTest(100, 30)
	if len(m.tabs) != 3 {
		t.Fatalf("tab awal = %d", len(m.tabs))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if !m.leader {
		t.Fatal("ctrl+x harus masuk mode leader")
	}
	m.Update(runes("w"))
	if len(m.tabs) != 2 {
		t.Fatalf("setelah leader w tab = %d, mau 2", len(m.tabs))
	}
	if m.leader {
		t.Error("leader harus konsumsi satu tombol")
	}

	m.tabs = m.tabs[:1]
	m.active = 0
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("w"))
	if len(m.tabs) != 1 {
		t.Errorf("tab terakhir tidak boleh hilang, dapat %d", len(m.tabs))
	}
	if !m.flashErr {
		t.Error("menutup tab terakhir harus memunculkan pesan error")
	}
}

func TestTabCycle(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.active != 1 {
		t.Errorf("tab aktif = %d, mau 1", m.active)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != 0 {
		t.Errorf("tab aktif = %d, mau 0", m.active)
	}
}

func TestOpenSymbolViaLeader(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("n"))
	if !m.prompt.open {
		t.Fatal("leader n harus membuka prompt simbol")
	}
	for _, r := range "xrp" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.prompt.open {
		t.Error("enter harus menutup prompt")
	}
	if len(m.tabs) != 4 {
		t.Fatalf("tab = %d, mau 4", len(m.tabs))
	}
	if got := m.tabs[m.active].sym.Native; got != "XRPIDR" {
		t.Errorf("tab aktif = %s", got)
	}
}

func TestOpenSymbolInvalid(t *testing.T) {
	m := newTest(100, 30)
	m.prompt.show()
	m.prompt.input.SetValue("bukan/simbol")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.flashErr {
		t.Error("simbol tidak valid harus memunculkan error")
	}
	if len(m.tabs) != 3 {
		t.Errorf("tab tidak boleh bertambah, dapat %d", len(m.tabs))
	}
}

func TestSidebarHiddenWhenNarrow(t *testing.T) {
	m := newTest(50, 20)
	if _, sideW := m.panes(50); sideW != 0 {
		t.Errorf("sidebar harus tersembunyi di 50 kolom, sideW=%d", sideW)
	}
	if _, sideW := m.panes(100); sideW == 0 {
		t.Error("sidebar harus tampil di 100 kolom")
	}
}

func TestSidebarFooter(t *testing.T) {
	m := newTest(100, 30)
	const innerH = 28
	lines := m.sidebarLines(24, innerH)
	if len(lines) != innerH {
		t.Fatalf("sidebar lines = %d, mau %d", len(lines), innerH)
	}
	if got := lines[len(lines)-1]; !strings.Contains(got, "AKa Project™") {
		t.Errorf("baris terakhir = %q, mau credit AKa Project™", got)
	}
	if got := lines[len(lines)-2]; !strings.Contains(got, "v"+version.Version) {
		t.Errorf("baris kedua terakhir = %q, mau versi v%s", got, version.Version)
	}
}

// TestSidebarLogRowsAlignedLikeCache memastikan baris LOG sejajar
// dengan baris CACHE: indentasi dua spasi yang sama dengan kv(),
// bukan mulai di kolom 0. Baris panjang tetap dipotong selebar
// sidebar, bukan meleset.
func TestSidebarLogRowsAlignedLikeCache(t *testing.T) {
	m := newTest(100, 30)
	m.log = []string{
		"profil IDX",
		"simbol lama tidak dihapus dari config: file terkunci",
	}
	lines := m.sidebarContent(24)
	stripped := make([]string, len(lines))
	for i, ln := range lines {
		stripped[i] = ansi.Strip(ln)
	}
	cacheIndent, logIdx := -1, -1
	for i, ln := range stripped {
		switch {
		case strings.HasPrefix(ln, "  sumber"):
			cacheIndent = len(ln) - len(strings.TrimLeft(ln, " "))
		case strings.TrimSpace(ln) == "LOG":
			logIdx = i
		}
	}
	if cacheIndent != 2 {
		t.Fatalf("indent baris CACHE = %d, mau 2 spasi (kv)", cacheIndent)
	}
	if logIdx < 0 {
		t.Fatalf("blok LOG tidak ditemukan:\n%s", strings.Join(stripped, "\n"))
	}
	rows := stripped[logIdx+1:]
	if len(rows) != len(m.log) {
		t.Fatalf("baris LOG = %d, mau %d:\n%s", len(rows), len(m.log), strings.Join(rows, " | "))
	}
	for i, row := range rows {
		if indent := len(row) - len(strings.TrimLeft(row, " ")); indent != cacheIndent {
			t.Errorf("baris LOG %d indent %d spasi, mau sejajar CACHE (%d): %q", i, indent, cacheIndent, row)
		}
		if !strings.HasPrefix(strings.TrimLeft(row, " "), "· ") {
			t.Errorf("baris LOG %d harus diawali bullet: %q", i, row)
		}
		if w := ansi.StringWidth(row); w > 24 {
			t.Errorf("baris LOG %d selebar %d kolom, mau <= 24: %q", i, w, row)
		}
	}
	if !strings.Contains(rows[0], "profil IDX") {
		t.Errorf("isi log pertama hilang: %q", rows[0])
	}
	if !strings.HasSuffix(strings.TrimRight(rows[1], " "), "…") {
		t.Errorf("baris log panjang harus dipotong ellipsis, dapat %q", rows[1])
	}
}

// TestStatusHintsUniformAcrossProfiles mengunci bug lama: hint kanan
// status bar ("? help  ^P cmd  ^X leader") hilang khusus di profil
// crypto, karena note crypto lebih panjang dari stock sehingga hint
// terdesak keluar — padahal perilaku UI harus seragam antar profil.
// Footer kini tidak memuat umur cache sehingga muat mulai 58 kolom.
func TestStatusHintsUniformAcrossProfiles(t *testing.T) {
	makeModel := func(mkt market.Market, source string, adjusted bool) *Model {
		m := newTest(100, 30)
		if mkt == market.IDX {
			m.switchProfile(market.IDX)
		}
		m.flash = ""
		tab := m.activeTab()
		rep := report.Dummy(tab.sym, fixed)
		rep.Source = source
		rep.Adjusted = adjusted
		rep.CacheAge = 3 * time.Minute
		tab.rep = rep
		tab.ready, tab.loading, tab.err = true, false, nil
		return m
	}
	models := map[string]*Model{
		"crypto": makeModel(market.Crypto, "indodax", false),
		"stock":  makeModel(market.IDX, "yahoo", true),
	}
	// Kata "adjusted" tetap penuh; nilainya yes/no di semua profil.
	// Footer memuat label profil singkat (Crypto/IDX/US) dan adjusted,
	// bukan sumber atau detail periode SMA/EMA.
	for name, want := range map[string][2]string{
		"crypto": {"Crypto", "adjusted no"},
		"stock":  {"IDX", "adjusted yes"},
	} {
		got := models[name].statusNote(models[name].activeTab())
		if !strings.Contains(got, want[0]) || !strings.Contains(got, want[1]) {
			t.Errorf("note %s = %q, mau memuat %q dan %q", name, got, want[0], want[1])
		}
		src := "indodax"
		if name == "stock" {
			src = "yahoo"
		}
		if strings.Contains(got, src) {
			t.Errorf("note %s = %q, tidak boleh memuat sumber %q", name, got, src)
		}
	}
	// Footer tidak pernah memuat umur cache, baik sidebar tampil maupun
	// ditutup; cache tetap tersedia di blok sidebar dan leader "c".
	closed := makeModel(market.Crypto, "indodax", false)
	closed.sidebar = false
	if got := closed.statusNote(closed.activeTab()); strings.Contains(got, "cache ") {
		t.Errorf("footer tanpa sidebar masih memuat cache: %q", got)
	}
	closedView := ansi.Strip(closed.statusView(70))
	if strings.Contains(closedView, "cache ") || !strings.Contains(closedView, "^P cmd") {
		t.Errorf("footer lebar 70 tanpa sidebar = %q, mau tanpa cache dan ber-hint", strings.TrimSpace(closedView))
	}
	for _, w := range []int{58, 60, 76, 80, 100} {
		for name, m := range models {
			view := m.statusView(w)
			got := ansi.Strip(view)
			for _, hint := range []string{"? help", "^P cmd", "^X leader"} {
				if !strings.Contains(got, hint) {
					t.Errorf("lebar %d profil %s: hint %q hilang dari status bar: %q", w, name, hint, strings.TrimSpace(got))
				}
			}
			if strings.Contains(got, "cache ") {
				t.Errorf("lebar %d profil %s: footer masih memuat laporan cache: %q", w, name, strings.TrimSpace(got))
			}
			if width := ansi.StringWidth(view); width != w {
				t.Errorf("lebar %d profil %s: status bar = %d kolom", w, name, width)
			}
		}
	}
}

// TestReportLinesHideDupMeta memastikan hanya item meta yang dobel
// dengan footer/sidebar (profil/adjusted/cache) yang dibuang dari baris
// meta atas di TUI; sumber dan asof tetap tampil.
func TestReportLinesHideDupMeta(t *testing.T) {
	m := newTest(100, 30)
	tab := m.activeTab()
	tab.ready, tab.loading = true, false
	tab.rep = report.Dummy(tab.sym, fixed)

	lines := m.reportLines()
	if len(lines) < 2 {
		t.Fatalf("reportLines terlalu pendek: %v", lines)
	}
	joined := strings.Join(lines, "\n")
	if strings.Contains(joined, "adjusted") || strings.Contains(joined, "cache 2m") ||
		strings.Contains(joined, "profil crypto") {
		t.Errorf("laporan TUI masih menampilkan meta yang sudah ada di footer/sidebar:\n%s", joined)
	}
	if !strings.Contains(joined, "dummy") {
		t.Errorf("sumber bukan duplikasi footer, harus tetap tampil:\n%s", joined)
	}
}

// TestPaletteShortcutColumnAligned memastikan semua shortcut di palette
// berakhir di kolom yang sama, termasuk baris "Buka simbol…" yang
// labelnya berelipsis, di lebar layar normal maupun sempit.
func TestPaletteShortcutColumnAligned(t *testing.T) {
	if got := paletteItems(keymap.Default())[0].hint; got != "ctrl+x n" {
		t.Fatalf("hint Buka simbol = %q, mau %q", got, "ctrl+x n")
	}

	th := NewTheme("dark", true, false)
	for _, w := range []int{40, 80} {
		p := newPalette(keymap.Default())
		p.show()
		visible := p.filtered
		if len(visible) > 8 {
			visible = visible[:8]
		}
		ends := map[int]bool{}
		for _, ln := range strings.Split(ansi.Strip(p.view(th, w, 24)), "\n") {
			trimmed := strings.TrimRight(ln, " │")
			for _, it := range visible {
				if it.hint != "" && strings.HasSuffix(trimmed, it.hint) {
					ends[ansi.StringWidth(trimmed)] = true
				}
			}
		}
		if len(ends) != 1 {
			t.Errorf("lebar %d: ujung shortcut tidak sejajar, posisi akhir = %v", w, ends)
		}
	}
}

func TestScrollClamped(t *testing.T) {
	m := newTest(80, 12)
	tab := m.activeTab()
	for i := 0; i < 200; i++ {
		m.Update(runes("j"))
	}
	lines := m.reportLines()
	wantMax := len(lines) - (12 - 2 - 2)
	if wantMax < 0 {
		wantMax = 0
	}
	if tab.scroll != wantMax {
		t.Errorf("scroll = %d, mau %d", tab.scroll, wantMax)
	}
	m.Update(runes("g"))
	if tab.scroll != 0 {
		t.Errorf("g harus ke atas, scroll=%d", tab.scroll)
	}
}

func TestHelpScrollsAndWraps(t *testing.T) {
	m := newTest(60, 10)
	m.Update(runes("?"))
	if !m.help {
		t.Fatal("? harus membuka bantuan")
	}
	if got := strings.Count(m.View(), "\n") + 1; got != 10 {
		t.Errorf("view bantuan = %d baris, mau 10", got)
	}
	inner := helpInnerWidth(60)
	lines := m.helpLines(inner)
	for _, ln := range lines {
		if w := ansi.StringWidth(ln); w > inner {
			t.Errorf("baris bantuan selebar %d > %d: %q", w, inner, ansi.Strip(ln))
		}
		if strings.Contains(ln, "…") {
			t.Errorf("baris bantuan terpotong di lebar 60: %q", ansi.Strip(ln))
		}
	}
	rendered := ansi.Strip(m.View())
	for _, ln := range strings.Split(rendered, "\n") {
		if w := ansi.StringWidth(ln); w > 60 {
			t.Errorf("baris tampilan bantuan selebar %d > 60: %q", w, ln)
		}
	}
	m.Update(runes("j"))
	if m.helpScroll != 1 {
		t.Errorf("j harus scroll 1 baris, dapat %d", m.helpScroll)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if m.helpScroll <= 1 {
		t.Errorf("pgdn harus scroll satu layar, dapat %d", m.helpScroll)
	}
	m.Update(runes("G"))
	if m.helpScroll != m.helpMaxScroll() || m.helpScroll == 0 {
		t.Errorf("G harus ke bawah (%d), max=%d", m.helpScroll, m.helpMaxScroll())
	}
	if got := ansi.Strip(m.View()); !strings.Contains(got, "esc tutup") {
		t.Errorf("halaman akhir bantuan tidak memuat footer:\n%s", got)
	}
	m.Update(runes("g"))
	if m.helpScroll != 0 {
		t.Errorf("g harus ke atas, dapat %d", m.helpScroll)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.help || m.helpScroll != 0 {
		t.Errorf("esc harus menutup bantuan (help=%v scroll=%d)", m.help, m.helpScroll)
	}
}

func TestASCIIViewIsPureASCII(t *testing.T) {
	m := New(Options{NoColor: true, ASCII: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 28})
	for _, view := range []string{
		m.View(),
		func() string { m.Update(tea.KeyMsg{Type: tea.KeyCtrlP}); return m.View() }(),
		func() string { m.Update(tea.KeyMsg{Type: tea.KeyEsc}); m.help = true; return m.View() }(),
	} {
		for _, r := range view {
			if r > 127 {
				t.Fatalf("mode ASCII masih memuat %q", r)
			}
		}
	}
}

func TestRefreshResetsScroll(t *testing.T) {
	m := newTest(80, 12)
	m.scrollTo(5)
	if m.activeTab().scroll == 0 {
		t.Skip("konten tidak cukup panjang untuk test scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("r"))
	if got := m.activeTab().scroll; got != 0 {
		t.Errorf("refresh harus reset scroll, dapat %d", got)
	}
	if got := m.activeTab().rep.CacheAge; got != 0 {
		t.Errorf("refresh harus set cache age 0, dapat %v", got)
	}
}

func TestThemePickerPreviewAndApply(t *testing.T) {
	m := newTest(100, 30)
	if m.theme.Name != "dark" || !m.theme.Dark {
		t.Fatalf("tema awal = %+v", m.theme)
	}
	m.runCommand("theme")
	if !m.themePick.open {
		t.Fatal("perintah tema harus membuka picker")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.theme.Name != "light" || m.theme.Dark {
		t.Errorf("preview harus ikut kursor: %+v", m.theme)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.themePick.open || m.theme.Name != "light" {
		t.Errorf("enter harus menerapkan light (name=%q open=%v)", m.theme.Name, m.themePick.open)
	}
	if got := strings.Count(m.View(), "\n") + 1; got != 30 {
		t.Errorf("view setelah ganti tema = %d baris", got)
	}
}

func TestThemePickerCancelRestores(t *testing.T) {
	m := newTest(100, 30)
	m.runCommand("theme")
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.theme.Name != "dark" {
		t.Errorf("esc harus mengembalikan dark, dapat %q", m.theme.Name)
	}
}

func TestKeyOverride(t *testing.T) {
	m := New(Options{
		NoColor: true,
		Keys:    map[string]string{"leader": "ctrl+a"},
		Now:     func() time.Time { return fixed },
	})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if m.leader {
		t.Error("ctrl+x harus nonaktif setelah override")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
	if !m.leader {
		t.Error("ctrl+a harus menjadi leader")
	}
}

func TestMouseWheelScrolls(t *testing.T) {
	m := newTest(80, 12)
	m.scrollTo(1 << 30)
	start := m.activeTab().scroll
	if start < 4 {
		t.Skip("konten tidak cukup panjang untuk test scroll")
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if got := m.activeTab().scroll; got != start-3 {
		t.Errorf("wheel up: scroll %d, mau %d", got, start-3)
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if got := m.activeTab().scroll; got != start {
		t.Errorf("wheel down: scroll %d, mau %d", got, start)
	}
}

func hasBraille(s string) bool {
	for _, r := range s {
		if r >= 0x2800 && r <= 0x28FF {
			return true
		}
	}
	return false
}

// TestSeasonGraphFollowsSidebar memastikan grafik winrate per bulan
// hanya tampil saat sidebar tersembunyi. Saat sidebar aktif, laporan
// memakai tabel teks biasa lengkap dengan kolom win, dan donat mini
// kembali muncul di sidebar.
func TestSeasonGraphFollowsSidebar(t *testing.T) {
	prepare := func(m *Model) {
		tab := m.activeTab()
		tab.ready, tab.loading = true, false
		tab.rep = report.Dummy(tab.sym, fixed)
	}
	seasonSection := func(lines []string) string {
		var b strings.Builder
		in := false
		for _, ln := range lines {
			if strings.Contains(ln, "Seasonality") {
				in = true
			}
			if !in {
				continue
			}
			b.WriteString(ln)
			b.WriteByte('\n')
			if strings.Contains(ln, "catatan:") {
				break
			}
		}
		return b.String()
	}

	narrow := newTest(50, 24) // sidebar tersembunyi (<63 kolom)
	prepare(narrow)
	season := seasonSection(narrow.reportLines())
	if !hasBraille(season) {
		t.Errorf("tanpa sidebar gauge winrate harus braille:\n%s", season)
	}
	if !strings.Contains(season, "⣿") {
		t.Errorf("tanpa sidebar gauge winrate harus tampil:\n%s", season)
	}
	if strings.Contains(season, "win ") {
		t.Errorf("tanpa sidebar kolom win tidak perlu tampil:\n%s", season)
	}

	wide := newTest(100, 30) // sidebar tampil
	prepare(wide)
	season = seasonSection(wide.reportLines())
	if hasBraille(season) {
		t.Errorf("dengan sidebar seasonality tidak boleh memuat grafik braille:\n%s", season)
	}
	if strings.Contains(season, "⣿") {
		t.Errorf("dengan sidebar gauge winrate harus hilang:\n%s", season)
	}
	if !strings.Contains(season, "bln") || !strings.Contains(season, "win") {
		t.Errorf("dengan sidebar tabel teks dengan header dan kolom win harus tampil:\n%s", season)
	}

	side := strings.Join(wide.sidebarLines(24, 44), "\n")
	if !strings.Contains(side, "KONSISTEN") {
		t.Errorf("sidebar harus memuat blok donat mini:\n%s", side)
	}
	if strings.Contains(side, "win ") {
		t.Errorf("sidebar tidak boleh mengulang winrate di teks:\n%s", side)
	}
	ins := wide.activeTab().rep.Insight
	if !strings.Contains(side, fmt.Sprintf("%.0f%%", ins.SteadyWin)) {
		t.Errorf("donat sidebar harus memuat winrate %.0f%%:\n%s", ins.SteadyWin, side)
	}
}

func TestToastShowsMessage(t *testing.T) {
	m := newTest(100, 30)
	m.setFlash("cache ditulis", false)
	view := m.View()
	if !strings.Contains(view, "cache ditulis") {
		t.Error("toast harus memuat pesan flash")
	}
	if got := strings.Count(view, "\n") + 1; got != 30 {
		t.Errorf("toast mengubah tinggi view: %d baris", got)
	}
}

func TestSidebarSparkline(t *testing.T) {
	m := newTest(100, 30)
	lines := m.sidebarLines(24, 28)
	found := false
	for _, ln := range lines {
		for _, r := range ln {
			if r >= '\u2800' && r <= '\u28ff' {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("sidebar harus memuat sparkline tren:\n%s", strings.Join(lines, "\n"))
	}
	if got := m.tabSparkline(m.activeTab(), 3); got != "" {
		t.Errorf("sparkline terlalu sempit (<4) harus kosong, dapat %q", got)
	}
}

func TestStaleSidebarAndToast(t *testing.T) {
	newStale := func(age time.Duration) *Model {
		m := New(Options{
			NoColor:  true,
			Now:      func() time.Time { return fixed },
			CacheTTL: time.Minute,
		})
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		tab := m.activeTab()
		tab.ready = true
		tab.loading = false
		tab.rep.CacheAge = age
		return m
	}

	stale := newStale(2 * time.Minute)
	if !stale.isStale(stale.activeTab()) {
		t.Fatal("umur 2m dengan TTL 1m harus stale")
	}
	joined := strings.Join(stale.sidebarLines(24, 28), "\n")
	if !strings.Contains(joined, "stale") || !strings.Contains(joined, "⚠") {
		t.Errorf("sidebar stale harus ada peringatan:\n%s", joined)
	}

	fresh := newStale(30 * time.Second)
	if fresh.isStale(fresh.activeTab()) {
		t.Fatal("umur 30s dengan TTL 1m tidak boleh stale")
	}
	if strings.Contains(strings.Join(fresh.sidebarLines(24, 28), "\n"), "status    stale") {
		t.Error("sidebar segar tidak boleh menampilkan status stale")
	}
}
