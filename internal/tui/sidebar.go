// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/version"
)

// cachedReportLines mengembalikan render.Lines laporan tab, memakai
// cache per tab bila kunci sama persis (generasi rep, lebar, tema,
// sidebar tampil, judul). Sumber/cache/adjusted sudah ada di status
// bar bawah dan blok CACHE sidebar, jadi HideDupMeta selalu true di
// jalur TUI; profil dan asof tetap tampil.
func (m *Model) cachedReportLines(t *tab, width int) []string {
	key := reportCacheKey{
		gen:        t.repGen,
		width:      width,
		theme:      m.theme.Name,
		noColor:    m.theme.NoColor,
		ascii:      m.theme.ASCII,
		hideSeason: m.sidebarShown(),
		title:      reportTitle(t.sym),
	}
	if t.linesOK && t.linesKey == key {
		return t.lines
	}
	lines := render.Lines(t.rep, render.Options{
		Width:           width,
		Styles:          m.theme.Report,
		ASCII:           m.theme.ASCII,
		HideSeasonGraph: key.hideSeason,
		HideDupMeta:     true,
		Title:           key.title,
	})
	t.lines, t.linesKey, t.linesOK = lines, key, true
	return lines
}

// sidebarShown true kalau sidebar benar-benar tampil pada ukuran layar
// sekarang (lebar >= 63 kolom). Dipakai untuk menyembunyikan grafik
// seasonality dan menampilkan tabelnya sebagai teks biasa.
func (m *Model) sidebarShown() bool {
	w, _ := m.termsize()
	_, sideW := m.panes(w)
	return sideW > 0
}
func (m *Model) metrics() (w, bodyH, mainW, sideW int) {
	w, h := m.termsize()
	bodyH = h - 2
	mainW, sideW = m.panes(w)
	return
}
func (m *Model) sidebarLines(width, height int) []string {
	key := m.sidebarCacheKeyFor(width, height)
	if m.sideOK && m.sideKey == key {
		return m.sideCache
	}
	lines := m.buildSidebarLines(width, height)
	m.sideCache, m.sideKey, m.sideOK = lines, key, true
	return lines
}

// sidebarCacheKeyFor menyusun kunci cache dari semua input
// sidebarContent+sysInfoLines: ukuran, tema, profil/tab aktif,
// keadaan semua tab profil (fingerprint), log, statistik sysinfo,
// TTL, dan skalar tab aktif (umur/sumber/adjusted/stale).
func (m *Model) sidebarCacheKeyFor(width, height int) sidebarCacheKey {
	key := sidebarCacheKey{
		width: width, height: height,
		theme: m.theme.Name, noColor: m.theme.NoColor, ascii: m.theme.ASCII,
		profile:   m.profile,
		active:    m.active,
		tabsHash:  m.tabsFingerprint(),
		logHash:   logFingerprint(m.log),
		ttl:       m.cacheTTL,
		ttlCrypto: m.cacheTTLs[market.Crypto],
		ttlIDX:    m.cacheTTLs[market.IDX],
		ttlUS:     m.cacheTTLs[market.US],
		stats:     m.stats,
	}
	if t := m.activeTab(); t != nil {
		key.activeAge = t.rep.CacheAge
		key.activeSource = t.rep.Source
		key.activeAdj = t.rep.Adjusted
		key.activeLoading = t.loading
		key.activeReady = t.ready
		key.activeErr = t.err != nil
		key.stale = m.isStale(t)
	}
	return key
}

// Fingerprint FNV-1a manual tanpa alokasi: cukup untuk membedakan
// keadaan tab/log antar-frame; perubahan isi rep produksi selalu
// menaikkan repGen.
func (m *Model) tabsFingerprint() uint64 {
	h := uint64(1469598103934665603)
	for _, i := range m.profileTabs() {
		t := &m.tabs[i]
		mixHashStr(&h, t.sym.Native)
		mixHash(&h, uint64(t.repGen))
		mixHashBool(&h, t.loading)
		mixHashBool(&h, t.ready)
		mixHashBool(&h, t.err != nil)
		if t.rep.Chart != nil {
			pts := t.rep.Chart.Points
			mixHash(&h, uint64(len(pts)))
			if len(pts) > 0 {
				mixHash(&h, math.Float64bits(pts[0].Close))
				mixHash(&h, math.Float64bits(pts[len(pts)-1].Close))
			}
		} else {
			mixHash(&h, ^uint64(0))
		}
	}
	return h
}
func (m *Model) buildSidebarLines(width, height int) []string {
	out := m.sidebarContent(width)

	credit := "AKa Project™"
	if m.theme.ASCII {
		credit = "AKa Project(TM)"
	}
	footer := append(m.sysInfoLines(width),
		m.theme.Muted.Render("v"+version.Version),
		m.theme.Muted.Render(credit),
	)
	if height <= 0 {
		return out
	}
	if height < len(footer) {
		footer = footer[len(footer)-height:]
	}
	room := height - len(footer)
	if room > 0 {
		footer = append([]string{""}, footer...)
		room--
	}
	if len(out) > room {
		out = out[:room]
	}
	for len(out) < room {
		out = append(out, "")
	}
	return append(out, footer...)
}

// tabBySeq mengembalikan tab dengan nomor muat seq, atau nil.
func (m *Model) tabBySeq(seq int) *tab {
	for i := range m.tabs {
		if m.tabs[i].seq == seq {
			return &m.tabs[i]
		}
	}
	return nil
}

// isStale true kalau umur cache tab sudah lewat TTL profil pasarnya.
func (m *Model) isStale(t *tab) bool {
	if t == nil {
		return false
	}
	ttl := m.cacheTTL
	if v, ok := m.cacheTTLs[t.sym.Market]; ok && v > 0 {
		ttl = v
	}
	return ttl > 0 && t != nil && t.ready && t.rep.CacheAge > ttl
}

// tabSparkline menggambar tren close tab sebagai satu baris mini selebar
// ruang yang tersisa di sidebar. Warna mengikuti arah keseluruhan jendela
// grafik (naik hijau, turun merah). Kosong kalau data belum siap/muat.
func (m *Model) tabSparkline(t *tab, width int) string {
	if width < 4 || t == nil || !t.ready || t.rep.Chart == nil {
		return ""
	}
	pts := t.rep.Chart.Points
	if len(pts) < 2 {
		return ""
	}
	values := make([]float64, len(pts))
	for i, p := range pts {
		values[i] = p.Close
	}
	spark := render.Sparkline(values, width, m.theme.ASCII)
	if spark == "" {
		return ""
	}
	switch {
	case values[len(values)-1] > values[0]:
		return m.theme.Up.Render(spark)
	case values[len(values)-1] < values[0]:
		return m.theme.Down.Render(spark)
	default:
		return m.theme.Muted.Render(spark)
	}
}
func (m *Model) sidebarContent(width int) []string {
	var out []string
	out = append(out, m.theme.Muted.Render("TAB · "+strings.ToUpper(profileLabel(m.profile))))
	for _, i := range m.profileTabs() {
		t := &m.tabs[i]
		mark := "  "
		style := m.theme.Text
		if i == m.active {
			mark = m.theme.Accent.Render("▸ ")
			style = m.theme.Accent.Bold(true)
		}
		if m.theme.ASCII && i == m.active {
			mark = m.theme.Accent.Render("> ")
		}
		line := mark + style.Render(t.sym.String())
		used := ansi.StringWidth(line)
		if spark := m.tabSparkline(t, width-used-1); spark != "" {
			line += " " + spark
		}
		out = append(out, truncate(line, width))
	}

	if t := m.activeTab(); t != nil {
		out = append(out, "", m.theme.Muted.Render("CACHE"))
		switch {
		case t.loading:
			out = append(out, truncate(m.kv("status", "memuat…", width), width))
		case t.err != nil && !t.ready:
			out = append(out, truncate(m.kv("status", "gagal", width), width))
		default:
			adj := "no"
			if t.rep.Adjusted {
				adj = "yes"
			}
			umur := report.FormatDuration(t.rep.CacheAge)
			umurLine := m.kv("umur", umur, width)
			if m.isStale(t) {
				umurLine = truncate(m.theme.Warn.Render(
					fmt.Sprintf("  %-9s %s ⚠", "umur", umur)), width)
			}
			out = append(out,
				m.kv("sumber", t.rep.Source, width),
				umurLine,
				m.kv("adjusted", adj, width),
			)
			if m.isStale(t) {
				out = append(out, truncate(m.theme.Warn.Render("  status    stale"), width))
			}
		}
	}

	if t := m.activeTab(); t != nil && t.ready && t.rep.Insight.HasSteady {
		// Donat mini winrate di sidebar. Ukurannya sengaja kecil supaya
		// tidak mendesak daftar simbol dan cache, dan posisinya ditengahkan
		// supaya tidak menempel ke tepi kiri.
		dw := width - 1
		if dw > 9 {
			dw = 9
		}
		if dw >= 6 {
			pad := (width - dw) / 2
			if pad < 0 {
				pad = 0
			}
			out = append(out, "", m.theme.Muted.Render("KONSISTEN"))
			for _, ln := range render.Donut(t.rep.Insight.SteadyWin, dw, render.Options{
				Styles: m.theme.Report,
				ASCII:  m.theme.ASCII,
			}) {
				out = append(out, strings.Repeat(" ", pad)+ln)
			}
			label := render.Month(int(t.rep.Insight.SteadyMonth))
			lpad := (width - ansi.StringWidth(label)) / 2
			if lpad < 0 {
				lpad = 0
			}
			out = append(out, truncate(strings.Repeat(" ", lpad)+m.theme.Muted.Render(label), width))
		}
	}

	if len(m.log) > 0 {
		out = append(out, "", m.theme.Muted.Render("LOG"))
		for _, l := range m.log {
			// Baris log memakai indentasi dan warna isi yang sama
			// dengan baris CACHE (kv): dua spasi di kiri, bullet
			// redup, lalu isi teks biasa. Sebelumnya log mulai di
			// kolom 0 dan seluruhnya redup, sehingga bloknya tampak
			// tidak sejajar dengan CACHE di atasnya.
			line := "  " + m.theme.Muted.Render("· ") + m.theme.Text.Render(l)
			out = append(out, truncate(line, width))
		}
	}
	return out
}
func (m *Model) kv(k, v string, width int) string {
	line := fmt.Sprintf("  %-9s %s", k, v)
	return truncate(m.theme.Text.Render(line), width)
}
