package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/source"
)

// loadTimeout membatasi satu fetch supaya UI tidak menggantung selamanya.
const loadTimeout = 45 * time.Second

func newSpinner() spinner.Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	return s
}

// anyLoading melaporkan apakah masih ada tab yang menunggu data.
func (m *Model) anyLoading() bool {
	for _, t := range m.tabs {
		if t.loading {
			return true
		}
	}
	return false
}

// loadTab memulai pemuatan satu tab. Hasilnya datang sebagai loadedMsg dan
// hanya dipakai kalau seq-nya masih yang terbaru untuk tab tersebut.
func (m *Model) loadTab(i int, force bool) tea.Cmd {
	if m.loader == nil || i < 0 || i >= len(m.tabs) {
		return nil
	}
	m.loadSeq++
	seq := m.loadSeq
	t := &m.tabs[i]
	if t.cancel != nil {
		t.cancel() // hentikan permintaan lama untuk tab ini
	}
	t.seq = seq
	t.loading = true
	t.err = nil

	loader := m.loader
	sym := t.sym
	ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
	t.cancel = cancel
	cmds := []tea.Cmd{func() tea.Msg {
		defer cancel()
		rep, err := loader.Load(ctx, sym, force)
		return loadedMsg{seq: seq, sym: sym.String(), rep: rep, err: err}
	}}
	// Mulai animasi spinner lagi kalau sebelumnya sudah berhenti (mis. refresh
	// setelah semua tab selesai dimuat).
	if !m.spinActive {
		m.spinActive = true
		cmds = append(cmds, m.spin.Tick)
	}
	return tea.Batch(cmds...)
}

// applyLoaded menyalin hasil ke tab yang seq-nya cocok.
func (m *Model) applyLoaded(msg loadedMsg) {
	for i := range m.tabs {
		t := &m.tabs[i]
		if t.seq != msg.seq {
			continue
		}
		t.loading = false
		if msg.err != nil {
			t.err = msg.err
			// Laporan lama (kalau ada) tetap ditampilkan; err muncul di header.
			m.addLog("gagal " + msg.sym)
			return
		}
		t.err = nil
		t.rep = msg.rep
		t.repGen++
		t.ready = true
		// Nama resmi dari laporan ikut ke simbol tab supaya judul
		// laporan memakai nama sumber, bukan hanya katalog.
		if msg.rep.Symbol.Name != "" {
			t.sym.Name = msg.rep.Symbol.Name
		}
		if i == m.active {
			m.scrollTo(0)
		}
		m.addLog(fmt.Sprintf("%s · %s", msg.sym, report.FormatDuration(msg.rep.CacheAge)))
		return
	}
}

// oppositeRetryCandidate adalah simbol profil lawan untuk tab ticker polos
// yang jalurnya tidak punya data (ErrNoData). Hanya tab bare yang boleh:
// simbol eksplisit (BBCA/IDR, BTC/USDT) maksudnya memang begitu.
func oppositeRetryCandidate(t *tab) (market.Symbol, bool) {
	if t == nil || !t.bare || t.err == nil || t.loading ||
		!errors.Is(t.err, source.ErrNoData) {
		return market.Symbol{}, false
	}
	return market.Opposite(t.sym)
}

// loadingLines menggambar keadaan memuat/gagal di dalam pane laporan.
func (m *Model) loadingLines(width int) []string {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	if t.err != nil && !t.ready {
		hint := "r coba lagi · n simbol lain"
		if alt, ok := oppositeRetryCandidate(t); ok {
			hint = "enter pindah ke profil " + profileLabel(alt.Market) +
				" (" + alt.Canonical() + ") · " + hint
		}
		return []string{
			"",
			" " + m.theme.Down.Render("gagal memuat "+t.sym.String()),
			"",
			" " + m.theme.Muted.Render(truncate(t.err.Error(), width-2)),
			"",
			" " + m.theme.Muted.Render(hint),
		}
	}
	label := "memuat " + t.sym.String() + "…"
	if t.ready {
		label = "memperbarui " + t.sym.String() + "…"
	}
	return []string{"", " " + m.spin.View() + " " + m.theme.Muted.Render(label)}
}

// statusNote adalah ringkasan singkat untuk status bar.
func (m *Model) statusNote(t *tab) string {
	if t == nil {
		return ""
	}
	if t.loading {
		if t.ready {
			return m.spin.View() + " memperbarui " + t.sym.String()
		}
		return m.spin.View() + " memuat " + t.sym.String()
	}
	if t.err != nil {
		return "gagal: " + truncate(t.err.Error(), 48)
	}
	// Footer memakai versi pendek saat sidebar tampil karena umur cache
	// sudah ada di blok CACHE sidebar; saat sidebar ditutup (atau
	// tersembunyi di layar sempit) footer kembali ke versi panjang
	// dengan umur cache.
	adj := "adjusted no"
	if t.rep.Adjusted {
		adj = "adjusted yes"
	}
	if m.sidebarShown() {
		return fmt.Sprintf("%s · %s", t.rep.Source, adj)
	}
	return fmt.Sprintf("%s · cache %s · %s", t.rep.Source, report.FormatDuration(t.rep.CacheAge), adj)
}

// cacheInfo adalah isi perintah leader "c" (status cache tab aktif).
func (m *Model) cacheInfo() string {
	t := m.activeTab()
	if t == nil {
		return "tidak ada tab"
	}
	if t.loading {
		return "sedang memuat " + t.sym.String()
	}
	if t.err != nil && !t.ready {
		return "belum ada data: " + t.err.Error()
	}
	candles := ""
	for _, n := range t.rep.Notes {
		if strings.Contains(n, "candle harian") {
			candles = " · " + n
			break
		}
	}
	return fmt.Sprintf("%s · sumber %s · umur %s%s",
		t.sym.String(), t.rep.Source, report.FormatDuration(t.rep.CacheAge), candles)
}
