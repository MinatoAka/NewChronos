package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/source"
)

func TestIdxOpenSymbolPersistsCanonical(t *testing.T) {
	path := writeConfig(t, `{
  "market": "idx",
  "symbols": ["BBCA.JK"],
  "profile": "stock"
}`)
	m := New(Options{
		NoColor:    true,
		Market:     market.IDX,
		Symbols:    []string{"BBCA.JK"},
		ConfigPath: path,
		Profile:    "stock",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	if got := m.tabs[0].sym.Native; got != "BBCA.JK" {
		t.Fatalf("tab awal = %q", got)
	}
	if !strings.Contains(m.prompt.description, "Yahoo IDX") {
		t.Errorf("deskripsi prompt = %q", m.prompt.description)
	}

	// Ticker polos harus diparse sebagai saham IDX dan disimpan kanonik.
	m.prompt.show()
	for _, r := range "tlkm" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != 2 || m.tabs[1].sym.Native != "TLKM.JK" {
		t.Fatalf("tab setelah buka = %+v", m.tabs)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK,TLKM.JK" {
		t.Errorf("symbols = %q", got)
	}

	// Tutup tab menghapus simbol yang sama meski input awal pakai ticker polos.
	m.active = 1
	m.closeTab()
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK" {
		t.Errorf("setelah tutup = %q", got)
	}
}

func TestCryptoPromptRejectsIdxSymbolUntilProfileSwitch(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto"
}`)
	m := New(Options{
		NoColor:    true,
		Symbols:    []string{"BTC/IDR"},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	if !strings.Contains(m.prompt.description, "Indodax") {
		t.Errorf("deskripsi prompt kripto harus jalur Indodax: %q", m.prompt.description)
	}

	// Simbol saham eksplisit ditolak di profil Crypto: tab tidak tercampur,
	// pengguna diarahkan pindah profil.
	m.prompt.show()
	for _, r := range "bbca.jk" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != 1 {
		t.Fatalf("saham tidak boleh membuka tab di profil Crypto: %+v", m.tabs)
	}
	if !m.flashErr || !strings.Contains(m.flash, "profil Stock") {
		t.Fatalf("flash harus mengarahkan ke profil Stock: %q err=%v", m.flash, m.flashErr)
	}

	// Pindah ke profil Stock: saham bawaan muncul semua, prompt jalur Yahoo.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("profil setelah tombol 2 = %s", m.profile)
	}
	if !strings.Contains(m.prompt.description, "Yahoo") {
		t.Errorf("prompt profil Stock harus jalur Yahoo: %q", m.prompt.description)
	}
	if got := m.activeTab().sym.Native; got != "BBCA.JK" {
		t.Fatalf("tab aktif profil Stock = %q, mau BBCA.JK", got)
	}

	// Di Stock, BBCA.JK diterima; config kripto tetap tidak berubah.
	m.prompt.show()
	for _, r := range "bbca.jk" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.activeTab().sym.Native != "BBCA.JK" {
		t.Fatalf("tab aktif setelah buka di Stock = %+v", m.activeTab().sym)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols config kripto tercampur saham: %q", got)
	}
}

func TestBareFailedTabMovesToStockProfile(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto"
}`)
	m := New(Options{
		NoColor:    true,
		Loader:     &stubLoader{},
		Symbols:    []string{"BTC/IDR"},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// Ticker polos di sesi kripto dibuka sebagai BBCA/IDR dan ikut tersimpan.
	m.prompt.show()
	for _, r := range "bbca" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != 2 || m.tabs[1].sym.Native != "BBCAIDR" || !m.tabs[1].bare {
		t.Fatalf("tab ticker polos = %+v", m.tabs)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,BBCA/IDR" {
		t.Fatalf("symbols setelah buka polos = %q", got)
	}

	// Simulasi gagal Indodax tidak ada data, persis tangkapan pengguna.
	m.tabs[1].ready = false
	m.tabs[1].loading = false
	m.tabs[1].err = fmt.Errorf("gagal ambil data BBCA/IDR: %w", source.ErrNoData)
	if !strings.Contains(m.View(), "enter pindah ke profil Stock") ||
		!strings.Contains(m.View(), "BBCA.JK") {
		t.Fatalf("hint error harus menawarkan pindah profil Stock:\n%s", m.View())
	}

	// Enter di pane error membuang tab kripto gagal itu, pindah ke profil
	// Stock, membuka BBCA.JK di sana, dan membersihkan config kripto.
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.profile != market.IDX {
		t.Fatalf("profil setelah enter = %s, mau idx", m.profile)
	}
	tab := m.activeTab()
	if tab.sym.Market != market.IDX || tab.sym.Native != "BBCA.JK" || tab.bare {
		t.Fatalf("tab aktif setelah pindah = %+v", tab.sym)
	}
	if tab.err != nil || !tab.loading {
		t.Errorf("tab saham harus memuat: err=%v loading=%v", tab.err, tab.loading)
	}
	for _, tc := range m.tabs {
		if tc.sym.Native == "BBCAIDR" {
			t.Fatalf("tab kripto gagal harus dibuang: %+v", m.tabs)
		}
	}
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols setelah pindah = %q, mau BTC/IDR saja", got)
	}
}

func TestErrorPanePlainKeysWork(t *testing.T) {
	m := New(Options{
		NoColor: true,
		Loader:  &stubLoader{},
		Symbols: []string{"BTC/IDR"},
		Now:     func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.tabs[0].ready = false
	m.tabs[0].loading = false
	m.tabs[0].err = fmt.Errorf("jaringan mati: %w", source.ErrNoData)

	m.Update(runes("n"))
	if !m.prompt.open {
		t.Fatal("n polos di pane error harus membuka prompt simbol")
	}
	m.prompt.hide()

	m.Update(runes("r"))
	if m.tabs[0].err != nil || !m.tabs[0].loading {
		t.Errorf("r polos harus memuat ulang: err=%v loading=%v", m.tabs[0].err, m.tabs[0].loading)
	}
}

func TestProfileTabsSegregateAndRouteInput(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto"
}`)
	m := New(Options{
		NoColor:    true,
		Loader:     &stubLoader{},
		Symbols:    []string{"BTC/IDR"},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	if m.profile != market.Crypto || m.activeTab().sym.Native != "BTCIDR" {
		t.Fatalf("awal harus profil Crypto BTC: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}

	// Tombol 2: profil Stock, saham bawaan semua muncul, hanya saham.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("profil setelah 2 = %s", m.profile)
	}
	for _, i := range m.profileTabs() {
		if m.tabs[i].sym.Market != market.IDX {
			t.Fatalf("tab profil Stock tercampur: %+v", m.tabs[i].sym)
		}
	}
	if got := m.profileTabCount(); got != 3 {
		t.Fatalf("tab Stock bawaan = %d, mau 3", got)
	}
	if view := m.View(); !strings.Contains(view, "Stock") || !strings.Contains(view, "BBCA") {
		t.Errorf("header Stock harus menampilkan sakelar dan BBCA:\n%s", view)
	}

	// Ticker polos di Stock otomatis jalur saham dan hanya sesi ini.
	m.prompt.show()
	for _, r := range "goto" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "GOTO.JK" {
		t.Fatalf("ticker polos di Stock = %q, mau GOTO.JK", got)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("saham sesi tidak boleh masuk config kripto: %q", got)
	}

	// Tab berikutnya tetap di dalam Stock.
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.activeTab().sym.Market != market.IDX {
		t.Fatalf("cycle keluar profil: %+v", m.activeTab().sym)
	}

	// Tombol 1 dan leader p kembali ke Crypto.
	m.Update(runes("1"))
	if m.profile != market.Crypto || m.activeTab().sym.Native != "BTCIDR" {
		t.Fatalf("kembali ke Crypto: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("p"))
	if m.profile != market.IDX || m.activeTab().sym.Market != market.IDX {
		t.Fatalf("leader p harus toggle ke Stock: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}

	// Kripto eksplisit ditolak di profil Stock.
	before := len(m.tabs)
	m.prompt.show()
	for _, r := range "btc/usdt" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != before || !m.flashErr || !strings.Contains(m.flash, "profil Crypto") {
		t.Errorf("BTC/USDT di Stock harus ditolak: tabs=%d flash=%q err=%v", len(m.tabs), m.flash, m.flashErr)
	}
}

func TestUSProfileYahooUniversal(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto"
}`)
	m := New(Options{
		NoColor:    true,
		Loader:     &stubLoader{},
		Symbols:    []string{"BTC/IDR"},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})

	// Bentuk US eksplisit ditolak di Crypto dengan arahan profil US.
	m.prompt.show()
	for _, r := range "aapl.us" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.flashErr || !strings.Contains(m.flash, "profil US") {
		t.Fatalf("AAPL.US di Crypto harus ditolak ke profil US: flash=%q err=%v", m.flash, m.flashErr)
	}

	// Tombol 3: profil US ter-seed saham bawaan, semua tab pasar US.
	m.Update(runes("3"))
	if m.profile != market.US {
		t.Fatalf("profil setelah 3 = %s", m.profile)
	}
	if got := m.profileTabCount(); got != 3 {
		t.Fatalf("tab US bawaan = %d, mau 3", got)
	}
	for _, i := range m.profileTabs() {
		if m.tabs[i].sym.Market != market.US {
			t.Fatalf("tab US tercampur: %+v", m.tabs[i].sym)
		}
	}
	if got := m.activeTab().sym.Native; got != "AAPL" {
		t.Fatalf("tab aktif US = %q, mau AAPL", got)
	}
	if !strings.Contains(m.prompt.description, "universal") {
		t.Errorf("prompt US harus Yahoo universal: %q", m.prompt.description)
	}

	// Ticker polos di US dikirim universal, termasuk indeks ^GSPC.
	m.prompt.show()
	for _, r := range "^gspc" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "^GSPC" {
		t.Fatalf("ticker di US = %q, mau ^GSPC", got)
	}

	// Leader p berputar Stock -> US.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("seharusnya Stock: %s", m.profile)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("p"))
	if m.profile != market.US || m.activeTab().sym.Market != market.US {
		t.Fatalf("leader p dari Stock harus ke US: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}

	// Simbol US sesi ini tidak masuk config kripto.
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols config tercampur US: %q", got)
	}
}

func TestStaleUsesMarketTTL(t *testing.T) {
	ttls := map[market.Market]time.Duration{market.Crypto: 5 * time.Minute, market.IDX: time.Hour}

	idx := New(Options{NoColor: true, Market: market.IDX, Symbols: []string{"BBCA.JK"}, CacheTTL: 5 * time.Minute, CacheTTLs: ttls, Now: func() time.Time { return fixed }})
	idx.tabs[0].rep.CacheAge = 9 * time.Minute
	if idx.isStale(idx.activeTab()) {
		t.Error("tab saham umur 9m tidak boleh stale dengan TTL stock 60m")
	}

	crypto := New(Options{NoColor: true, Symbols: []string{"BTC/IDR"}, CacheTTL: 5 * time.Minute, CacheTTLs: ttls, Now: func() time.Time { return fixed }})
	crypto.tabs[0].rep.CacheAge = 9 * time.Minute
	if !crypto.isStale(crypto.activeTab()) {
		t.Error("tab kripto umur 9m harus stale dengan TTL crypto 5m")
	}
}

func TestIdxNoPersistKeepsConfig(t *testing.T) {
	path := writeConfig(t, `{
  "market": "idx",
  "symbols": ["BBCA.JK"],
  "profile": "stock"
}`)
	m := New(Options{
		NoColor:    true,
		Market:     market.IDX,
		Symbols:    []string{"BBCA.JK"},
		ConfigPath: path,
		Profile:    "stock",
		NoPersist:  true,
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.prompt.show()
	for _, r := range "tlkm" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK" {
		t.Errorf("NoPersist harus membiarkan config, dapat %q", got)
	}
}
