// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/keymap"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// Loader mengambil laporan untuk satu simbol. Implementasi produksi ada di
// package job; tes memakai stub.
type Loader interface {
	Load(ctx context.Context, sym market.Symbol, force bool) (report.Report, error)
}

// ChartDaysSetter adalah Loader opsional yang bisa mengganti jumlah candle
// grafik saat runtime (dipakai perintah "Chart days" di palette). Loader yang
// tidak mengimplementasikannya tetap aman: nilainya hanya disimpan di config.
type ChartDaysSetter interface {
	SetChartDays(days int)
}

type focus int

const (
	focusReport focus = iota
	focusSidebar
)

// Options mengatur tampilan awal TUI.
type Options struct {
	Theme   string
	NoColor bool
	ASCII   bool
	Symbols []string
	// SymbolsByMarket adalah daftar simbol tersimpan per profil dari
	// config (profiles.<profil>.symbols). Dipakai untuk mengisi tab
	// profil lain saat pertama kali dikunjungi; tanpa ini profil lain
	// mulai dari bawaan kode. Symbols tetap yang dipakai untuk profil
	// awal yang aktif.
	SymbolsByMarket map[market.Market][]string
	Loader          Loader
	Now             func() time.Time
	// Keys berisi override keybind dari config (aksi → nama tombol).
	Keys map[string]string
	// ConfigPath adalah path ke file config.json. Kalau ada, pilihan tema,
	// chart days, dan simbol baru disimpan ke file ini.
	ConfigPath string
	// Profile adalah nama profil aktif yang dipakai untuk menulis chart_days.
	Profile string
	// ChartDays adalah jumlah candle grafik awal (dari config atau flag).
	ChartDays int
	// CacheTTL dipakai untuk menandai data stale (CacheAge > TTL).
	// Nol berarti deteksi stale dimatikan.
	CacheTTL time.Duration
	// CacheTTLs menimpa TTL per pasar untuk deteksi stale per profil.
	CacheTTLs map[market.Market]time.Duration
	// Market menentukan profil awal yang aktif (crypto/idx). Kosong berarti crypto.
	Market market.Market
	// NoPersist mematikan penulisan daftar simbol ke config.json; dipakai
	// pemanggil langsung/tes yang tidak mau file config tersentuh.
	NoPersist bool
}

type tab struct {
	sym     market.Symbol
	rep     report.Report
	ready   bool
	err     error
	loading bool
	scroll  int
	seq     int
	cancel  context.CancelFunc
	// bare true kalau tab dibuka dari ticker polos di prompt; hanya tab
	// seperti ini yang boleh ditawarkan pindah ke profil lawan saat
	// jalurnya tidak punya data.
	bare bool
	// repGen naik setiap t.rep diganti di jalur produksi (applyLoaded,
	// refresh dummy); jadi bagian kunci cache render.Lines.
	repGen   int
	lines    []string
	linesKey reportCacheKey
	linesOK  bool
}

// reportCacheKey adalah identitas cache render.Lines satu tab. Semua
// input Options render.Lines dari jalur TUI tercakup: lebar, gaya
// tema (nama + NoColor + ASCII), HideSeasonGraph, dan judul.
type reportCacheKey struct {
	gen        int
	width      int
	theme      string
	noColor    bool
	ascii      bool
	hideSeason bool
	title      string
}

// Model adalah root Bubble Tea.
type Model struct {
	width, height int
	theme         Theme
	noColor       bool
	ascii         bool
	keys          keymap.Map
	loader        Loader
	spin          spinner.Model
	tabs          []tab
	active        int
	sidebar       bool
	focus         focus
	leader        bool
	leaderSeq     int
	help          bool
	helpScroll    int
	pal           palette
	prompt        promptState
	daysPrompt    promptState
	themePick     themePicker
	flash         string
	flashErr      bool
	flashSeq      int
	log           []string
	now           func() time.Time
	loadSeq       int
	spinActive    bool
	configPath    string
	profileName   string
	chartDays     int
	cacheTTL      time.Duration
	cacheTTLs     map[market.Market]time.Duration
	market        market.Market
	// profile adalah tab profil yang sedang ditampilkan: semua tab di
	// dalamnya sepasar, dan input simbol selalu mengikuti profil ini.
	profile market.Market
	// lastActiveNative mengingat tab terakhir tiap profil supaya pindah
	// profil kembali ke simbol yang sedang dilihat.
	lastActiveNative map[market.Market]string
	// profileSymbols mengingat daftar simbol tersimpan tiap profil
	// supaya profil yang tab-nya lagi kosong bisa di-seed dari config.
	profileSymbols map[market.Market][]string
	noPersist      bool
	// Keadaan sampel sysinfo sidebar (lihat sysinfo.go). Baseline CPU
	// proses dan sistem dipisah supaya yang satu gagal tidak
	// membatalkan yang lain.
	stats             sysStats
	statsPrevProc     uint64
	statsPrevBusy     uint64
	statsPrevTotal    uint64
	statsProcPrevAt   time.Time
	statsSysPrevAt    time.Time
	statsProcBaseline bool
	statsSysBaseline  bool
	// Cache sidebarLines: frame spinner/ketikan tidak me-render ulang
	// sidebar bila kunci (ukuran, tema, keadaan tab, log, statistik
	// sysinfo, TTL) tidak berubah.
	sideCache []string
	sideKey   sidebarCacheKey
	sideOK    bool
}

// sidebarCacheKey adalah identitas cache sidebarLines.
type sidebarCacheKey struct {
	width, height int
	theme         string
	noColor       bool
	ascii         bool
	profile       market.Market
	active        int
	tabsHash      uint64
	logHash       uint64
	activeAge     time.Duration
	activeSource  string
	activeAdj     bool
	activeLoading bool
	activeReady   bool
	activeErr     bool
	stale         bool
	ttl           time.Duration
	ttlCrypto     time.Duration
	ttlIDX        time.Duration
	ttlUS         time.Duration
	stats         sysStats
}

const (
	leaderTimeout = 3 * time.Second
	flashTimeout  = 5 * time.Second
	maxLog        = 6
)

type leaderExpireMsg struct{ seq int }
type flashExpireMsg struct{ seq int }

// loadedMsg membawa hasil satu kali load. seq mencocokkan pesan dengan tab
// supaya hasil lama tidak menimpa permintaan yang lebih baru.
type loadedMsg struct {
	seq int
	sym string
	rep report.Report
	err error
}

// New membuat model awal. Tanpa Loader (mis. tes), tab langsung berisi data
// dummy; dengan Loader, tiap tab dimuat asinkron lewat Init.
func New(opts Options) *Model {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	mkt := opts.Market
	if mkt == "" {
		mkt = market.Crypto
	}
	keys, err := keymap.New(opts.Keys)
	if err != nil {
		// Config sudah memvalidasi; jangan gagal start kalau dipanggil langsung.
		keys = keymap.Default()
	}
	m := &Model{
		width:            80,
		height:           24,
		theme:            NewTheme(opts.Theme, opts.NoColor, opts.ASCII),
		noColor:          opts.NoColor,
		ascii:            opts.ASCII,
		keys:             keys,
		loader:           opts.Loader,
		spin:             newSpinner(),
		sidebar:          true,
		pal:              newPalette(keys),
		prompt:           newPrompt(mkt),
		daysPrompt:       newDaysPrompt(),
		themePick:        newThemePicker(),
		now:              now,
		configPath:       opts.ConfigPath,
		profileName:      opts.Profile,
		chartDays:        opts.ChartDays,
		cacheTTL:         opts.CacheTTL,
		cacheTTLs:        opts.CacheTTLs,
		market:           mkt,
		profile:          mkt,
		lastActiveNative: make(map[market.Market]string),
		noPersist:        opts.NoPersist,
	}

	m.profileSymbols = make(map[market.Market][]string, len(opts.SymbolsByMarket)+1)
	for pm, syms := range opts.SymbolsByMarket {
		m.profileSymbols[pm] = append([]string(nil), syms...)
	}
	symbols := opts.Symbols
	if len(symbols) == 0 {
		symbols = m.profileSymbols[mkt]
	}
	if len(symbols) == 0 {
		symbols = market.DefaultSymbols(mkt)
	}
	// Daftar profil awal selalu dari tab yang benar-benar dibuka.
	m.profileSymbols[mkt] = append([]string(nil), symbols...)
	for _, raw := range symbols {
		sym, err := market.ParseFor(mkt, raw)
		if err != nil || sym.Market != mkt {
			continue
		}
		m.tabs = append(m.tabs, m.newTab(sym))
	}
	if len(m.tabs) == 0 {
		defaults := market.DefaultSymbols(mkt)
		if len(defaults) == 0 {
			defaults = market.DefaultSymbols(market.Crypto)
			m.market = market.Crypto
			m.profile = market.Crypto
			m.profileSymbols[m.market] = append([]string(nil), defaults...)
		}
		sym, _ := market.ParseFor(m.market, defaults[0])
		m.tabs = append(m.tabs, m.newTab(sym))
	}
	if m.loader != nil {
		m.addLog(fmt.Sprintf("mulai · %d tab · profil %s, memuat data",
			len(m.tabs), profileLabel(m.profile)))
	} else {
		m.addLog(fmt.Sprintf("mulai · %d tab dummy · profil %s",
			len(m.tabs), profileLabel(m.profile)))
	}
	return m
}

// newTab membuat satu tab; tanpa Loader langsung berisi data dummy.
func (m *Model) newTab(sym market.Symbol) tab {
	t := tab{sym: sym, loading: m.loader != nil}
	if m.loader == nil {
		t.rep = report.Dummy(sym, m.now())
		t.ready = true
		t.loading = false
	}
	return t
}

// profileTabs mengembalikan indeks global tab-tab di profil aktif.
func (m *Model) profileTabs() []int {
	var out []int
	for i, t := range m.tabs {
		if t.sym.Market == m.profile {
			out = append(out, i)
		}
	}
	return out
}

func (m *Model) profileTabCount() int { return len(m.profileTabs()) }

// Init memuat semua tab yang belum siap secara paralel.
func (m *Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.tabs {
		if m.loader != nil && !m.tabs[i].ready {
			cmds = append(cmds, m.loadTab(i, false))
		}
	}
	cmds = append(cmds, statsTickCmd())
	return tea.Batch(cmds...)
}

// persistEnabled melaporkan apakah model boleh menulis config.json.
// Semua jalur tulis (simbol per profil, chart days, tema) wajib lewat
// gerbang ini supaya NoPersist benar-benar tidak menyentuh file apa
// pun — itu yang menjaga tes dan pemanggil langsung tetap hermetic.
func (m *Model) persistEnabled() bool {
	return m.configPath != "" && !m.noPersist
}

// Compile-time guard: Model memenuhi tea.Model.
var _ tea.Model = (*Model)(nil)
