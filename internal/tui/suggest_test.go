package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

func typeRunes(m *Model, s string) {
	for _, r := range s {
		m.Update(runes(string(r)))
	}
}

func TestFilterSuggestionsByNameKeyword(t *testing.T) {
	cases := []struct {
		mkt  market.Market
		q    string
		want string
	}{
		{market.US, "dow", "^DJI"},
		{market.US, "s&p", "^GSPC"},
		{market.US, "s&p 500", "^GSPC"},
		{market.US, "sp500", "^GSPC"},
		{market.US, "nasdaq composite", "^IXIC"},
		{market.US, "%5EIXIC", "^IXIC"},
		{market.US, "ihsg", "^JKSE"},
		{market.US, "apple", "AAPL"},
		{market.US, "tesla", "TSLA"},
		{market.IDX, "bca", "BBCA.JK"},
		{market.IDX, "telkom", "TLKM.JK"},
		{market.IDX, "bank", "BBCA.JK"},
		{market.Crypto, "bitcoin", "BTC/IDR"},
		{market.Crypto, "solana", "SOL/IDR"},
	}
	for _, tc := range cases {
		got := filterSuggestions(symbolCatalog(tc.mkt), tc.q)
		if len(got) == 0 {
			t.Errorf("%s %q: tidak ada saran", tc.mkt, tc.q)
			continue
		}
		if got[0].ticker != tc.want {
			t.Errorf("%s %q: saran pertama = %q, mau %q (semua: %+v)", tc.mkt, tc.q, got[0].ticker, tc.want, got)
		}
	}

	// Mengetik ^ saja menampilkan indeks gabungan, bukan saham tunggal.
	got := filterSuggestions(symbolCatalog(market.US), "^")
	if len(got) == 0 {
		t.Fatal("query ^ harus menghasilkan saran indeks")
	}
	for _, s := range got {
		if !strings.HasPrefix(s.ticker, "^") {
			t.Errorf("query ^ menghasilkan saran non-indeks %q", s.ticker)
		}
	}

	// Query kosong = seluruh daftar, supaya saran langsung tampil
	// begitu prompt dibuka tanpa mengetik apa pun.
	if all := filterSuggestions(symbolCatalog(market.US), ""); len(all) < 20 {
		t.Errorf("query kosong harus menampilkan seluruh katalog, dapat %d", len(all))
	}
}

// TestCatalogSeparatedPerProfile memastikan katalog tiap profil
// tidak bercampur: IDX hanya ticker .JK, Crypto hanya pasangan /IDR,
// US tidak memuat keduanya.
func TestCatalogSeparatedPerProfile(t *testing.T) {
	for _, s := range symbolCatalog(market.IDX) {
		if !strings.HasSuffix(s.ticker, ".JK") {
			t.Errorf("katalog IDX tercampur ticker non-.JK: %q", s.ticker)
		}
	}
	for _, s := range symbolCatalog(market.Crypto) {
		if !strings.Contains(s.ticker, "/IDR") {
			t.Errorf("katalog Crypto tercampur ticker non-/IDR: %q", s.ticker)
		}
	}
	for _, s := range symbolCatalog(market.US) {
		if strings.HasSuffix(s.ticker, ".JK") || strings.Contains(s.ticker, "/IDR") {
			t.Errorf("katalog US tercampur ticker profil lain: %q", s.ticker)
		}
	}
	// Indeks gabungan bertanda ^ harus ada di katalog universal (US),
	// bukan di profil lain. IHSG (^JKSE) termasuk di sini karena ia
	// indeks gabungan universal, bukan saham IDX tunggal .JK.
	us := map[string]bool{}
	for _, s := range symbolCatalog(market.US) {
		us[s.ticker] = true
	}
	for _, idx := range []string{"^GSPC", "^DJI", "^IXIC", "^JKSE"} {
		if !us[idx] {
			t.Errorf("katalog universal (US) tidak memuat indeks %q", idx)
		}
	}
	for _, s := range symbolCatalog(market.IDX) {
		if s.ticker == "^JKSE" {
			t.Errorf("IHSG tidak boleh masuk katalog IDX: ia saham gabungan universal")
		}
	}
}

func newUSPromptModel(width, height int) *Model {
	m := New(Options{NoColor: true, Market: market.US, Symbols: []string{"AAPL"}, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func TestPromptSuggestionListVisibleOnOpen(t *testing.T) {
	m := newUSPromptModel(80, 30)
	m.showPrompt()
	if !m.prompt.open {
		t.Fatal("prompt harus terbuka")
	}
	if len(m.prompt.filtered) == 0 {
		t.Fatal("daftar saran harus langsung terisi saat prompt dibuka")
	}
	view := m.View()
	for _, want := range []string{"^GSPC", "S&P 500", "^DJI", "Dow Jones"} {
		if !strings.Contains(view, want) {
			t.Errorf("daftar saran otomatis tidak memuat %q:\n%s", want, view)
		}
	}
}

func TestPromptKeywordOpensIndex(t *testing.T) {
	// Pengguna tidak hafal kode: cukup ketik nama "dow", enter membuka
	// tab indeks ^DJI dari saran terpilih.
	m := newUSPromptModel(100, 30)
	m.showPrompt()
	typeRunes(m, "dow")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "^DJI" {
		t.Fatalf("setelah enter dari keyword dow: tab = %q, mau ^DJI", got)
	}
}

func TestPromptArrowPicksSuggestion(t *testing.T) {
	// Tanpa mengetik: panah bawah memilih saran berikutnya, enter
	// membukanya. Prompt dibuka langsung (tanpa refresh tab) supaya
	// urutan katalog murni: ^GSPC lalu ^DJI.
	m := newUSPromptModel(100, 30)
	m.prompt.show()
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "^DJI" {
		t.Fatalf("panah bawah + enter: tab = %q, mau ^DJI", got)
	}
}

// TestReportTitleFullName memastikan saham di dalam laporan tampil
// nama lengkapnya dari katalog, bukan hanya kode; kripto tetap
// pasangan. Header atas tetap symbol saja supaya ringkas.
func TestReportTitleFullName(t *testing.T) {
	cases := []struct {
		mkt  market.Market
		raw  string
		want string
	}{
		{market.IDX, "BBCA.JK", "Bank BCA (BBCA)"},
		{market.IDX, "TLKM.JK", "Telkom Indonesia (TLKM)"},
		{market.US, "AAPL", "Apple (AAPL)"},
		{market.US, "^GSPC", "S&P 500 (^GSPC)"},
		{market.US, "^JKSE", "IHSG (IDX Composite) (^JKSE)"},
		{market.Crypto, "BTC/IDR", "BTC/IDR"},
		{market.IDX, "ZZZZ.JK", "ZZZZ"}, // di luar katalog: jatuh ke kode
	}
	for _, tc := range cases {
		sym, err := market.ParseFor(tc.mkt, tc.raw)
		if err != nil {
			t.Fatalf("ParseFor(%s, %q): %v", tc.mkt, tc.raw, err)
		}
		if got := reportTitle(sym); got != tc.want {
			t.Errorf("reportTitle(%s %q) = %q, mau %q", tc.mkt, tc.raw, got, tc.want)
		}
	}

	// Header atas profil IDX tetap symbol saja (ringkas); nama lengkap
	// hanya tampil di dalam laporan.
	m := New(Options{NoColor: true, Market: market.IDX, Symbols: []string{"BBCA.JK"}, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	head := m.headerView(100)
	if !strings.Contains(head, "[BBCA]") {
		t.Errorf("header IDX harus tetap menampilkan symbol tab aktif:\n%s", head)
	}
	if strings.Contains(head, "Bank BCA") {
		t.Errorf("header IDX tidak boleh menampilkan nama lengkap:\n%s", head)
	}
	if got := ansi.StringWidth(head); got > 100 {
		t.Errorf("header melebar: %d > 100", got)
	}
	// Garis atas kotak laporan hanya simbol singkat; baris judul
	// pertama isi laporan tetap nama lengkap (dicek di bawah).
	if view := m.View(); !strings.Contains(view, "laporan · BBCA") || strings.Contains(view, "laporan · Bank BCA") {
		t.Errorf("judul kotak laporan harus simbol singkat:\n%s", view)
	}
	tab := m.activeTab()
	tab.ready, tab.loading = true, false
	tab.rep = report.Dummy(tab.sym, fixed)
	lines := m.reportLines()
	if len(lines) == 0 || !strings.Contains(lines[0], "Bank BCA (BBCA)") {
		t.Errorf("baris judul pertama laporan harus nama lengkap, dapat %q", lines)
	}

	// Nama resmi dari sumber (longName Yahoo) mengalahkan katalog,
	// dan ikut tersinkron ke simbol tab setelah load selesai.
	rep := report.Dummy(tab.sym, fixed)
	rep.Symbol.Name = "Bank Central Asia Tbk."
	m.applyLoaded(loadedMsg{seq: tab.seq, sym: tab.sym.String(), rep: rep})
	if got := m.activeTab().sym.Name; got != "Bank Central Asia Tbk." {
		t.Fatalf("applyLoaded harus menyinkronkan nama resmi ke tab: %q", got)
	}
	if got, want := reportTitle(m.activeTab().sym), "Bank Central Asia Tbk. (BBCA)"; got != want {
		t.Errorf("reportTitle dengan nama resmi = %q, mau %q", got, want)
	}
	if lines := m.reportLines(); len(lines) == 0 || lines[0] != "Bank Central Asia Tbk. (BBCA)" {
		t.Errorf("judul laporan harus nama resmi sumber, dapat %q", lines)
	}
	// Header atas tetap symbol walau nama resmi sudah ada.
	if head := m.headerView(100); strings.Contains(head, "Bank Central") || !strings.Contains(head, "[BBCA]") {
		t.Errorf("header harus tetap symbol saja:\n%s", head)
	}
}

func TestPromptViewStillExactHeight(t *testing.T) {
	for _, size := range []struct{ w, h int }{{40, 12}, {80, 24}, {50, 10}} {
		m := newUSPromptModel(size.w, size.h)
		m.showPrompt()
		lines := strings.Split(m.View(), "\n")
		if len(lines) != size.h {
			t.Errorf("%dx%d: View prompt = %d baris, mau %d:\n%s", size.w, size.h, len(lines), size.h, m.View())
		}
		for _, ln := range lines {
			if got := ansi.StringWidth(ln); got > size.w {
				t.Errorf("%dx%d: baris %d kolom melebihi lebar: %q", size.w, size.h, got, ln)
			}
		}
	}
}
