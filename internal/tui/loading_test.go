package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

type stubLoader struct {
	rep   report.Report
	err   error
	calls int
	force bool
}

func (s *stubLoader) Load(ctx context.Context, sym market.Symbol, force bool) (report.Report, error) {
	s.calls++
	s.force = force
	if s.err != nil {
		return report.Report{}, s.err
	}
	r := s.rep
	r.Symbol = sym
	return r, nil
}

func loadedModel(t *testing.T, load *stubLoader) *Model {
	t.Helper()
	m := New(Options{NoColor: true, Loader: load, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 26})
	return m
}

// execLoad menjalankan cmd hasil loadTab dan mengambil loadedMsg tanpa
// mengeksekusi tick spinner (bagian kedua batch).
func execLoad(t *testing.T, cmd tea.Cmd) loadedMsg {
	t.Helper()
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		if len(batch) == 0 {
			t.Fatal("batch load kosong")
		}
		msg = batch[0]()
	}
	lm, ok := msg.(loadedMsg)
	if !ok {
		t.Fatalf("msg = %T, mau loadedMsg", msg)
	}
	return lm
}

func TestLoaderTabsStartLoading(t *testing.T) {
	m := loadedModel(t, &stubLoader{})
	if len(m.tabs) != 3 {
		t.Fatalf("tab = %d", len(m.tabs))
	}
	for _, tab := range m.tabs {
		if tab.ready || !tab.loading {
			t.Errorf("tab %s harus loading: ready=%v loading=%v", tab.sym, tab.ready, tab.loading)
		}
	}
	if !strings.Contains(m.View(), "memuat BTC/IDR") {
		t.Error("pane harus menampilkan status memuat")
	}
}

func TestLoadAppliesReport(t *testing.T) {
	load := &stubLoader{rep: report.Report{Source: "indodax", Profile: "crypto 20/50/200", Close: 150, CacheAge: 0}}
	m := loadedModel(t, load)

	msg := execLoad(t, m.loadTab(0, true))
	m.Update(msg)
	tab := &m.tabs[0]
	if !tab.ready || tab.loading || tab.err != nil {
		t.Errorf("tab belum selesai: ready=%v loading=%v err=%v", tab.ready, tab.loading, tab.err)
	}
	if tab.rep.Close != 150 {
		t.Errorf("laporan tidak masuk: %+v", tab.rep)
	}
	if !load.force {
		t.Error("force harus diteruskan ke loader")
	}
	note := m.statusNote(tab)
	if !strings.Contains(note, "Crypto") {
		t.Errorf("status bar harus menyebut profil singkat, dapat %q", note)
	}
	if strings.Contains(note, "indodax") || strings.Contains(note, "20/50/200") {
		t.Errorf("status bar harus singkat tanpa sumber/detail, dapat %q", note)
	}
}

func TestStaleLoadIgnored(t *testing.T) {
	load := &stubLoader{rep: report.Report{Close: 1}}
	m := loadedModel(t, load)

	first := execLoad(t, m.loadTab(0, false))
	m.loadTab(0, true) // seq lebih baru, hasil lama harus diabaikan
	m.Update(first)
	if m.tabs[0].ready {
		t.Error("hasil dengan seq lama tidak boleh diterapkan")
	}
}

func TestLoadErrorShown(t *testing.T) {
	m := loadedModel(t, &stubLoader{err: errors.New("HTTP 429")})
	m.Update(execLoad(t, m.loadTab(0, false)))

	tab := &m.tabs[0]
	if tab.err == nil || tab.ready {
		t.Fatalf("tab = %+v", tab)
	}
	view := m.View()
	if !strings.Contains(view, "gagal memuat BTC/IDR") || !strings.Contains(view, "HTTP 429") {
		t.Errorf("view tidak menampilkan error:\n%s", view)
	}
}

func TestRefreshForcesLoad(t *testing.T) {
	load := &stubLoader{rep: report.Report{Close: 1}}
	m := loadedModel(t, load)
	m.Update(execLoad(t, m.loadTab(0, false)))
	load.force = false

	cmd := m.runCommand("refresh")
	if cmd == nil {
		t.Fatal("refresh harus mengembalikan cmd saat loader aktif")
	}
	m.Update(execLoad(t, cmd))
	if !load.force {
		t.Error("refresh harus memaksa fetch ulang")
	}
}
