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
	if !m.flashErr || !strings.Contains(m.flash, "profil IDX") {
		t.Fatalf("flash harus mengarahkan ke profil IDX: %q err=%v", m.flash, m.flashErr)
	}

	// Pindah ke profil IDX: saham bawaan muncul semua, prompt jalur Yahoo.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("profil setelah tombol 2 = %s", m.profile)
	}
	if !strings.Contains(m.prompt.description, "Yahoo") {
		t.Errorf("prompt profil IDX harus jalur Yahoo: %q", m.prompt.description)
	}
	if got := m.activeTab().sym.Native; got != "BBCA.JK" {
		t.Fatalf("tab aktif profil IDX = %q, mau BBCA.JK", got)
	}

	// Di IDX, BBCA.JK diterima; config kripto tetap tidak berubah.
	m.prompt.show()
	for _, r := range "bbca.jk" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.activeTab().sym.Native != "BBCA.JK" {
		t.Fatalf("tab aktif setelah buka di IDX = %+v", m.activeTab().sym)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols config kripto tercampur saham: %q", got)
	}
}

func TestBareFailedTabMovesToIDXProfile(t *testing.T) {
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
	if !strings.Contains(m.View(), "enter pindah ke profil IDX") ||
		!strings.Contains(m.View(), "BBCA.JK") {
		t.Fatalf("hint error harus menawarkan pindah profil IDX:\n%s", m.View())
	}

	// Enter di pane error membuang tab kripto gagal itu, pindah ke profil
	// IDX, membuka BBCA.JK di sana, dan membersihkan config kripto.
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

	// Tombol 2: profil IDX, saham bawaan semua muncul, hanya saham.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("profil setelah 2 = %s", m.profile)
	}
	for _, i := range m.profileTabs() {
		if m.tabs[i].sym.Market != market.IDX {
			t.Fatalf("tab profil IDX tercampur: %+v", m.tabs[i].sym)
		}
	}
	if got := m.profileTabCount(); got != 3 {
		t.Fatalf("tab IDX bawaan = %d, mau 3", got)
	}
	if view := m.View(); !strings.Contains(view, "IDX") || !strings.Contains(view, "BBCA") {
		t.Errorf("header IDX harus menampilkan sakelar dan BBCA:\n%s", view)
	}

	// Ticker polos di IDX otomatis jalur saham dan tersimpan di profil IDX.
	m.prompt.show()
	for _, r := range "goto" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "GOTO.JK" {
		t.Fatalf("ticker polos di IDX = %q, mau GOTO.JK", got)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("saham IDX tidak boleh masuk daftar kripto aktif: %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.IDX), ","); !strings.Contains(got, "GOTO.JK") {
		t.Errorf("GOTO.JK harus tersimpan di profil IDX: %q", got)
	}

	// Tab berikutnya tetap di dalam IDX.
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
		t.Fatalf("leader p harus toggle ke IDX: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}

	// Kripto eksplisit ditolak di profil IDX.
	before := len(m.tabs)
	m.prompt.show()
	for _, r := range "btc/usdt" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != before || !m.flashErr || !strings.Contains(m.flash, "profil Crypto") {
		t.Errorf("BTC/USDT di IDX harus ditolak: tabs=%d flash=%q err=%v", len(m.tabs), m.flash, m.flashErr)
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

	// Leader p berputar IDX -> US.
	m.Update(runes("2"))
	if m.profile != market.IDX {
		t.Fatalf("seharusnya IDX: %s", m.profile)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("p"))
	if m.profile != market.US || m.activeTab().sym.Market != market.US {
		t.Fatalf("leader p dari IDX harus ke US: profil=%s tab=%+v", m.profile, m.activeTab().sym)
	}

	// Simbol US tersimpan di profil US, daftar kripto aktif tidak tercampur.
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols config tercampur US: %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); !strings.Contains(got, "^GSPC") {
		t.Errorf("^GSPC harus tersimpan di profil US: %q", got)
	}
}

// TestProfileSymbolsPersistAndSeedFromConfig memastikan tab profil
// lain di-seed dari config per profil (bukan hardcode bawaan) dan
// simbol yang dibuka/ditutup di profil itu tersimpan ke daftar
// profilnya sendiri, sementara config aktif crypto tidak berubah.
func TestProfileSymbolsPersistAndSeedFromConfig(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto",
  "profiles": {
    "stock": {"symbols": ["GOTO.JK"]},
    "us": {"symbols": ["^DJI"]}
  }
}`)
	m := New(Options{
		NoColor: true,
		Loader:  &stubLoader{},
		Symbols: []string{"BTC/IDR"},
		SymbolsByMarket: map[market.Market][]string{
			market.IDX: {"GOTO.JK"},
			market.US:  {"^DJI"},
		},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})

	// Profil IDX di-seed dari config tersimpan, bukan 3 saham bawaan kode.
	m.Update(runes("2"))
	if got := m.profileTabCount(); got != 1 {
		t.Fatalf("tab IDX dari config = %d, mau 1 (GOTO.JK saja)", got)
	}
	if got := m.activeTab().sym.Native; got != "GOTO.JK" {
		t.Fatalf("tab aktif IDX = %q, mau GOTO.JK dari config", got)
	}

	m.showPrompt()
	for _, r := range "antm" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "ANTM.JK" {
		t.Fatalf("tab setelah buka di IDX = %q, mau ANTM.JK", got)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.SymbolsFor(market.IDX), ","); got != "GOTO.JK,ANTM.JK" {
		t.Errorf("symbols IDX tersimpan = %q", got)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols crypto tercampur IDX: %q", got)
	}
	if cfg.Market != market.Crypto {
		t.Errorf("market config berubah: %s", cfg.Market)
	}

	// Profil US juga dari config, dan buka/tutup tersimpan di profil US.
	m.Update(runes("3"))
	if got := m.activeTab().sym.Native; got != "^DJI" {
		t.Fatalf("tab aktif US = %q, mau ^DJI dari config", got)
	}
	m.showPrompt()
	for _, r := range "^gspc" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := m.activeTab().sym.Native; got != "^GSPC" {
		t.Fatalf("tab setelah buka di US = %q, mau ^GSPC", got)
	}
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); got != "^DJI,^GSPC" {
		t.Errorf("symbols US tersimpan = %q", got)
	}

	m.closeTab()
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); got != "^DJI" {
		t.Errorf("symbols US setelah tutup tab = %q", got)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols crypto berubah: %q", got)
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
