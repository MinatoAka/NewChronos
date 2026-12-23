// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/keymap"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/version"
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

// profileLabel adalah nama tab profil untuk satu pasar. Nama tampilnya
// Crypto/IDX/US mengikuti pasternya; kunci profil internal di config
// untuk IDX tetap "stock" supaya config lama tidak rusak.
func profileLabel(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "IDX"
	case market.US:
		return "US"
	default:
		return "Crypto"
	}
}

// defaultProfileName adalah nama profil config bawaan untuk satu pasar.
func defaultProfileName(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "stock"
	case market.US:
		return "us"
	default:
		return "crypto"
	}
}

// nextProfile berputar Crypto -> IDX -> US -> Crypto.
func nextProfile(mkt market.Market) market.Market {
	switch mkt {
	case market.Crypto:
		return market.IDX
	case market.IDX:
		return market.US
	default:
		return market.Crypto
	}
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

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampScroll()
		return m, nil
	case tea.KeyMsg:
		if m.pal.open {
			return m.updatePalette(msg)
		}
		if m.prompt.open {
			return m.updatePrompt(msg)
		}
		if m.daysPrompt.open {
			return m.updateDaysPrompt(msg)
		}
		if m.themePick.open {
			return m.updateThemePicker(msg)
		}
		if m.help {
			if msg.String() == "esc" || msg.String() == "q" || msg.String() == "enter" || msg.String() == " " ||
				m.keys.Has("help", msg.String()) {
				m.help = false
			}
			return m, nil
		}
		return m.handleKey(msg)
	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			m.scrollBy(-3)
		case tea.MouseButtonWheelDown:
			m.scrollBy(3)
		}
		return m, nil
	case statsTickMsg:
		now := time.Now()
		if m.now != nil {
			now = m.now()
		}
		m.sampleStats(now)
		return m, statsTickCmd()
	case leaderExpireMsg:
		if msg.seq == m.leaderSeq {
			m.leader = false
		}
		return m, nil
	case flashExpireMsg:
		if msg.seq == m.flashSeq {
			m.flash = ""
			m.flashErr = false
		}
		return m, nil
	case browserOpenMsg:
		if msg.err != nil {
			return m, m.setFlash("gagal membuka browser: "+msg.err.Error(), true)
		}
		return m, m.setFlash("membuka Saweria di browser", false)
	case loadedMsg:
		m.applyLoaded(msg)
		if t := m.tabBySeq(msg.seq); t != nil && m.isStale(t) {
			return m, m.setFlash("⚠ data "+t.sym.String()+" stale ("+
				report.FormatDuration(t.rep.CacheAge)+")", true)
		}
		return m, nil
	case spinner.TickMsg:
		if !m.anyLoading() {
			m.spinActive = false
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()

	if m.leader {
		m.leader = false
		switch {
		case m.keys.Has("quit", k):
			return m, tea.Quit
		case m.keys.Has("open", k):
			return m, m.showPrompt()
		case m.keys.Has("close", k):
			return m, m.closeTab()
		case m.keys.Has("sidebar", k):
			m.sidebar = !m.sidebar
			m.addLog("sidebar " + onOff(m.sidebar))
			return m, nil
		case m.keys.Has("profile", k):
			return m, m.switchProfile(nextProfile(m.profile))
		case m.keys.Has("refresh", k):
			return m, m.refresh()
		case m.keys.Has("cache", k):
			return m, m.setFlash(m.cacheInfo(), false)
		case m.keys.Has("export", k):
			return m, m.exportJSON()
		case m.keys.Has("focus_left", k):
			m.focus = focusReport
			return m, nil
		case m.keys.Has("focus_right", k):
			m.focus = focusSidebar
			return m, nil
		}
		return m, nil
	}

	switch {
	case m.keys.Has("quit", k):
		return m, tea.Quit
	case m.keys.Has("leader", k):
		m.leader = true
		m.leaderSeq++
		seq := m.leaderSeq
		return m, tea.Tick(leaderTimeout, func(time.Time) tea.Msg { return leaderExpireMsg{seq} })
	case m.keys.Has("palette", k):
		return m, m.pal.show()
	case m.keys.Has("help", k):
		m.help = true
		return m, nil
	case m.keys.Has("profile_crypto", k):
		return m, m.switchProfile(market.Crypto)
	case m.keys.Has("profile_stock", k):
		return m, m.switchProfile(market.IDX)
	case m.keys.Has("profile_us", k):
		return m, m.switchProfile(market.US)
	}

	if k == "esc" {
		m.focus = focusReport
		return m, nil
	}
	if m.keys.Has("next_tab", k) {
		m.cycleTab(1)
		return m, nil
	}
	if m.keys.Has("prev_tab", k) {
		m.cycleTab(-1)
		return m, nil
	}

	if m.focus == focusSidebar {
		switch k {
		case "j", "down":
			m.cycleTab(1)
		case "k", "up":
			m.cycleTab(-1)
		case "enter", "l":
			m.focus = focusReport
		}
		return m, nil
	}

	// Di pane error, tombol polos yang dijanjikan hint benar-benar bekerja:
	// r coba lagi, n buka simbol lain, enter pindah ke profil lawan untuk
	// ticker polos yang tidak ada datanya di jalur profil ini.
	if t := m.activeTab(); t != nil && t.err != nil && !t.ready && !t.loading {
		switch k {
		case "enter":
			if _, ok := oppositeRetryCandidate(t); ok {
				return m, m.moveActiveTabToOppositeProfile()
			}
		case "r":
			return m, m.refresh()
		case "n":
			return m, m.showPrompt()
		}
	}

	switch k {
	case "j", "down":
		m.scrollBy(1)
	case "k", "up":
		m.scrollBy(-1)
	case "pgdown", "ctrl+f", " ":
		m.scrollBy(m.pageSize())
	case "pgup", "ctrl+b":
		m.scrollBy(-m.pageSize())
	case "g", "home":
		m.scrollTo(0)
	case "G", "end":
		m.scrollTo(1 << 30)
	}
	return m, nil
}

func (m *Model) updatePalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+p":
		m.pal.hide()
		return m, nil
	case "enter":
		it, ok := m.pal.selected()
		m.pal.hide()
		if !ok {
			return m, nil
		}
		return m, m.runCommand(it.id)
	case "up", "ctrl+k":
		m.pal.move(-1)
		return m, nil
	case "down", "ctrl+j":
		m.pal.move(1)
		return m, nil
	case "tab":
		m.pal.move(1)
		return m, nil
	case "shift+tab":
		m.pal.move(-1)
		return m, nil
	}
	var cmd tea.Cmd
	m.pal.input, cmd = m.pal.input.Update(msg)
	m.pal.refilter()
	return m, cmd
}

// profileNumber adalah tombol langsung untuk satu profil (1/2/3).
func profileNumber(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "2"
	case market.US:
		return "3"
	default:
		return "1"
	}
}

// parsePromptSymbol menafsirkan input form "Buka simbol" terhadap profil
// aktif. Ticker polos selalu mengikuti profil (Crypto→Indodax, IDX/US→
// Yahoo). Bentuk eksplisit dari profil lawan ditolak dengan arahan pindah
// profil, supaya isi tiap tab profil tidak pernah tercampur.
func parsePromptSymbol(profile market.Market, raw string) (market.Symbol, bool, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	explicit := market.Market("")
	switch {
	case market.LooksIDX(v):
		explicit = market.IDX
	case market.LooksUS(v):
		explicit = market.US
	case strings.Contains(v, "/") || strings.HasSuffix(v, market.QuoteUSDT) || strings.HasSuffix(v, market.QuoteIDR):
		explicit = market.Crypto
	}
	if explicit != "" {
		sym, err := market.ParseFor(explicit, v)
		if err == nil && profile != explicit {
			return sym, false, fmt.Errorf(
				"simbol %s bukan profil %s — pindah ke profil %s dulu (tombol %s / ctrl+x p)",
				sym.Canonical(), profileLabel(profile), profileLabel(explicit), profileNumber(explicit))
		}
		return sym, false, err
	}
	sym, err := market.ParseFor(profile, raw)
	return sym, err == nil, err
}

// showPrompt membuka prompt simbol sesudah menyegarkan daftar saran:
// tab profil aktif lebih dulu (dinamis dari sesi ini), lalu katalog
// bawaan per profil.
func (m *Model) showPrompt() tea.Cmd {
	m.refreshPromptSuggestions()
	return m.prompt.show()
}

func (m *Model) refreshPromptSuggestions() {
	if !m.prompt.suggest {
		return
	}
	seen := make(map[string]bool)
	var out []symbolSuggestion
	for _, t := range m.tabs {
		if t.sym.Market != m.profile {
			continue
		}
		tick := t.sym.Canonical()
		key := strings.ToUpper(tick)
		if seen[key] {
			continue
		}
		seen[key] = true
		item := symbolSuggestion{ticker: tick, name: suggestionName(m.profile, tick)}
		item.prepare()
		out = append(out, item)
	}
	for _, s := range symbolCatalog(m.profile) {
		key := strings.ToUpper(s.ticker)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	m.prompt.all = out
	m.prompt.refilterSuggestions()
}

func (m *Model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.prompt.hide()
		return m, nil
	case "up", "ctrl+k":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(-1)
		}
		return m, nil
	case "down", "ctrl+j":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(1)
		}
		return m, nil
	case "tab":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(1)
			return m, nil
		}
	case "shift+tab":
		if m.prompt.suggest {
			m.prompt.moveSuggestion(-1)
			return m, nil
		}
	case "enter":
		// Hitung ulang dari isi terakhir: teks bisa diubah langsung
		// lewat SetValue, bukan hanya lewat ketikan. Pilihan panah
		// dipertahankan supaya enter membuka saran yang dipilih.
		m.prompt.refilterSuggestionsKeepCursor()
		raw := strings.TrimSpace(m.prompt.input.Value())
		if sug, ok := m.prompt.selectedSuggestion(); ok && m.prompt.suggest {
			raw = sug.ticker
		}
		m.prompt.hide()
		if raw == "" {
			return m, nil
		}
		sym, bare, err := parsePromptSymbol(m.profile, raw)
		if err != nil {
			return m, m.setFlash(err.Error(), true)
		}
		return m, m.openSymbolBare(sym, bare)
	}
	var cmd tea.Cmd
	m.prompt.input, cmd = m.prompt.input.Update(msg)
	m.prompt.refilterSuggestions()
	return m, cmd
}

func (m *Model) updateDaysPrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.daysPrompt.hide()
		return m, nil
	case "enter":
		raw := strings.TrimSpace(m.daysPrompt.input.Value())
		m.daysPrompt.hide()
		if raw == "" {
			return m, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return m, m.setFlash("chart days harus angka 10..365", true)
		}
		return m, m.setChartDays(n)
	}
	var cmd tea.Cmd
	m.daysPrompt.input, cmd = m.daysPrompt.input.Update(msg)
	return m, cmd
}

// persistEnabled melaporkan apakah model boleh menulis config.json.
// Semua jalur tulis (simbol per profil, chart days, tema) wajib lewat
// gerbang ini supaya NoPersist benar-benar tidak menyentuh file apa
// pun — itu yang menjaga tes dan pemanggil langsung tetap hermetic.
func (m *Model) persistEnabled() bool {
	return m.configPath != "" && !m.noPersist
}

func (m *Model) updateThemePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+p":
		m.theme = m.themePick.original
		m.themePick.hide()
		return m, m.setFlash("tema dibatalkan", false)
	case "enter":
		it, ok := m.themePick.selected()
		m.themePick.hide()
		if !ok {
			return m, nil
		}
		m.theme = m.previewTheme(it.Name)
		m.addLog("tema: " + it.Label)
		if m.persistEnabled() {
			cfg := &config.Config{Theme: it.Name}
			if err := cfg.Save(m.configPath); err != nil {
				m.addLog("tema tidak disimpan: " + err.Error())
			}
		}
		return m, m.setFlash("tema: "+it.Label, false)
	case "up", "ctrl+k":
		m.themePick.move(-1)
		m.previewSelectedTheme()
		return m, nil
	case "down", "ctrl+j":
		m.themePick.move(1)
		m.previewSelectedTheme()
		return m, nil
	case "tab":
		m.themePick.move(1)
		m.previewSelectedTheme()
		return m, nil
	case "shift+tab":
		m.themePick.move(-1)
		m.previewSelectedTheme()
		return m, nil
	}
	var cmd tea.Cmd
	m.themePick.input, cmd = m.themePick.input.Update(msg)
	m.themePick.refilter()
	m.previewSelectedTheme()
	return m, cmd
}

func (m *Model) previewSelectedTheme() {
	if it, ok := m.themePick.selected(); ok {
		m.theme = m.previewTheme(it.Name)
	}
}

func (m *Model) previewTheme(name string) Theme {
	return NewTheme(name, m.noColor, m.ascii)
}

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

// View menyusun header, body, dan status bar dengan tinggi tepat.
func (m *Model) View() string {
	w, h := m.termsize()
	bodyH := h - 2
	if bodyH < 4 {
		bodyH = 4
	}

	header := m.headerView(w)
	status := m.statusView(w)

	var body string
	switch {
	case m.pal.open:
		body = center(m.pal.view(m.theme, w, bodyH), w, bodyH)
	case m.prompt.open:
		body = center(m.prompt.view(m.theme, w, bodyH), w, bodyH)
	case m.daysPrompt.open:
		body = center(m.daysPrompt.view(m.theme, w, bodyH), w, bodyH)
	case m.themePick.open:
		body = center(m.themePick.view(m.theme, w, bodyH), w, bodyH)
	case m.help:
		body = center(m.helpView(w, bodyH), w, bodyH)
	default:
		body = m.mainView(w, bodyH)
		if m.flash != "" {
			body = m.toastOverlay(body, w, bodyH)
		}
	}
	view := header + "\n" + body + "\n" + status
	if m.theme.ASCII {
		view = render.ASCIIString(view)
	}
	return view
}

// toastOverlay menempelkan notifikasi kecil di kanan bawah body tanpa
// mengubah tinggi layout. Notifikasi juga tetap tampil di status bar, jadi
// pesan tidak hilang saat overlay lain dibuka.
func (m *Model) toastOverlay(body string, areaW, areaH int) string {
	maxW := areaW - 8
	if maxW < 6 {
		return body
	}
	msg := ansi.Truncate(m.flash, maxW, "…")
	msgW := ansi.StringWidth(msg)
	style, border := m.theme.Text, m.theme.BorderFocus
	if m.flashErr {
		style, border = m.theme.Down, m.theme.Down
	}
	box := drawBox("", []string{" " + style.Render(msg) + " "}, msgW+6, 3,
		border, m.theme.Accent.Bold(true), m.theme.ASCII)

	lines := strings.Split(body, "\n")
	tlines := strings.Split(box, "\n")
	if len(lines) < len(tlines) {
		return body
	}
	startY := len(lines) - len(tlines)
	startX := areaW - ansi.StringWidth(tlines[0])
	if startX < 0 {
		startX = 0
	}
	for i, tl := range tlines {
		lines[startY+i] = padRight(strings.Repeat(" ", startX)+tl, areaW)
	}
	return strings.Join(lines, "\n")
}

func (m *Model) termsize() (int, int) {
	w, h := m.width, m.height
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	if w < 20 {
		w = 20
	}
	if h < 8 {
		h = 8
	}
	return w, h
}

func (m *Model) headerView(w int) string {
	mark := "◆"
	if m.theme.ASCII {
		mark = "*"
	}
	line := m.theme.Accent.Bold(true).Render(mark + " NewChronos")
	// Sakelar tab profil: Crypto (Indodax), IDX (Yahoo), US (universal).
	for _, pm := range []market.Market{market.Crypto, market.IDX, market.US} {
		label := " " + profileLabel(pm) + " "
		if pm == m.profile {
			if m.theme.NoColor || m.theme.ASCII {
				label = " [" + profileLabel(pm) + "] "
			}
			line += m.theme.TabActive.Render(label)
		} else {
			line += m.theme.TabIdle.Render(label)
		}
		line += " "
	}
	line += m.theme.Muted.Render("· ")
	idxs := m.profileTabs()
	for pos, i := range idxs {
		t := m.tabs[i]
		// Header atas tetap ringkas: symbol saja. Nama lengkap saham
		// tampil di judul di dalam laporan (reportTitle).
		label := " " + t.sym.String() + " "
		if i == m.active {
			if m.theme.NoColor || m.theme.ASCII {
				label = " [" + t.sym.String() + "] "
			}
			line += m.theme.TabActive.Render(label)
		} else {
			line += m.theme.TabIdle.Render(label)
		}
		if pos < len(idxs)-1 {
			line += " "
		}
	}
	return padRight(truncate(line, w), w)
}

func (m *Model) statusView(w int) string {
	mode := "NORMAL"
	modeStyle := m.theme.Accent.Bold(true)
	switch {
	case m.pal.open:
		mode = "PALETTE"
	case m.prompt.open:
		mode = "INPUT"
	case m.themePick.open:
		mode = "THEME"
	case m.help:
		mode = "HELP"
	case m.leader:
		mode, modeStyle = "LEADER", m.theme.Warn
	case m.focus == focusSidebar:
		mode = "SIDEBAR"
	}

	left := " " + modeStyle.Render(mode) + "  "
	if m.flash != "" {
		st := m.theme.Text
		if m.flashErr {
			st = m.theme.Down
		}
		left += st.Render(m.flash)
	} else if t := m.activeTab(); t != nil {
		left += m.theme.Muted.Render(m.statusNote(t))
	}

	right := ""
	if w >= 76 {
		right = m.theme.Muted.Render(fmt.Sprintf("%s help  %s cmd  %s leader ",
			m.keys.Primary("help"), m.keys.Primary("palette"), m.keys.Primary("leader")))
	}

	leftW, rightW := ansi.StringWidth(left), ansi.StringWidth(right)
	if rightW > 0 && leftW+rightW > w {
		// Hint kanan selalu tampil di lebar >= 76 supaya seragam antar
		// profil. Sebelumnya hint dibuang bila sisi kiri kepanjangan —
		// dan note crypto selalu lebih panjang dari stock ("indodax ·
		// adjusted no" vs "yahoo · adjusted yes") — sehingga hint hilang khusus
		// di crypto pada lebar yang sama. Sekarang sisi kirilah yang
		// dipotong; pesannya tetap utuh lewat toast di body.
		left = truncate(left, w-rightW)
		leftW = ansi.StringWidth(left)
	}
	if leftW > w {
		left = truncate(left, w)
		leftW = ansi.StringWidth(left)
	}
	line := left + strings.Repeat(" ", w-leftW-rightW) + right
	return padRight(line, w)
}

func (m *Model) mainView(w, bodyH int) string {
	mainW, sideW := m.panes(w)
	if m.profileTabCount() == 0 {
		return drawBox("laporan", []string{"", "  belum ada tab di profil " + profileLabel(m.profile) + " · ctrl+p → Buka simbol…"},
			mainW, bodyH, m.theme.Border, m.theme.Muted, m.theme.ASCII)
	}

	t := m.activeTab()
	mainBorder := m.theme.Border
	if m.focus == focusReport {
		mainBorder = m.theme.BorderFocus
	}
	// Garis atas kotak hanya simbol singkat; nama lengkap panjang
	// tetap tampil sebagai baris pertama isi laporan.
	left := drawBox("laporan · "+t.sym.String(), m.reportWindow(mainW-4, bodyH-2),
		mainW, bodyH, mainBorder, m.theme.Accent.Bold(true), m.theme.ASCII)
	if sideW == 0 {
		return left
	}

	sideBorder := m.theme.Border
	if m.focus == focusSidebar {
		sideBorder = m.theme.BorderFocus
	}
	right := drawBox("simbol · cache", m.sidebarLines(sideW-4, bodyH-2),
		sideW, bodyH, sideBorder, m.theme.Muted, m.theme.ASCII)

	return joinSideBySide(left, right)
}

// panes menghitung lebar pane kiri/kanan. Sidebar otomatis hilang di layar
// sempit (<63 kolom) supaya laporan tetap terbaca.
func (m *Model) panes(w int) (mainW, sideW int) {
	if m.sidebar && w >= 63 {
		sideW = clampInt(w/4, 22, 30)
		if w-sideW-1 >= 40 {
			return w - sideW - 1, sideW
		}
	}
	return w, 0
}

func (m *Model) reportWindow(width, height int) []string {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	if !t.ready {
		return m.loadingLines(width)
	}
	lines := m.cachedReportLines(t, width)
	maxScroll := len(lines) - height
	if maxScroll < 0 {
		maxScroll = 0
	}
	if t.scroll > maxScroll {
		t.scroll = maxScroll
	}
	if t.scroll < 0 {
		t.scroll = 0
	}
	end := t.scroll + height
	if end > len(lines) {
		end = len(lines)
	}
	return lines[t.scroll:end]
}

func (m *Model) scrollBy(delta int) {
	t := m.activeTab()
	if t == nil {
		return
	}
	m.scrollTo(t.scroll + delta)
}

func (m *Model) scrollTo(pos int) {
	t := m.activeTab()
	if t == nil {
		return
	}
	_, bodyH, _, _ := m.metrics()
	height := bodyH - 2
	if height < 1 {
		height = 1
	}
	maxScroll := len(m.reportLines()) - height
	if maxScroll < 0 {
		maxScroll = 0
	}
	t.scroll = clampInt(pos, 0, maxScroll)
}

func (m *Model) pageSize() int {
	_, bodyH, _, _ := m.metrics()
	n := bodyH - 3
	if n < 3 {
		n = 3
	}
	return n
}

func (m *Model) clampScroll() {
	if t := m.activeTab(); t != nil {
		m.scrollTo(t.scroll)
	}
}

func (m *Model) reportLines() []string {
	t := m.activeTab()
	if t == nil {
		return nil
	}
	_, _, mainW, _ := m.metrics()
	return m.cachedReportLines(t, mainW-4)
}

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
func mixHash(h *uint64, v uint64) {
	for i := 0; i < 8; i++ {
		*h ^= (v >> (8 * i)) & 0xff
		*h *= 1099511628211
	}
}

func mixHashStr(h *uint64, s string) {
	for i := 0; i < len(s); i++ {
		*h ^= uint64(s[i])
		*h *= 1099511628211
	}
	*h ^= 0xff
	*h *= 1099511628211
}

func mixHashBool(h *uint64, b bool) {
	if b {
		*h ^= 1
	}
	*h *= 1099511628211
}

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

func logFingerprint(log []string) uint64 {
	h := uint64(1469598103934665603)
	mixHash(&h, uint64(len(log)))
	for _, l := range log {
		mixHashStr(&h, l)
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

func (m *Model) helpView(areaW, areaH int) string {
	type group struct {
		title string
		rows  [][2]string
	}
	groups := []group{
		{"Navigasi", [][2]string{
			{m.keys.Primary("palette"), "command palette"},
			{m.keys.Primary("help"), "tampilkan / tutup bantuan"},
			{m.keys.Primary("next_tab") + " / " + m.keys.Primary("prev_tab"), "tab simbol berikutnya / sebelumnya (di profil aktif)"},
			{m.keys.Primary("profile_crypto") + " / " + m.keys.Primary("profile_stock") + " / " + m.keys.Primary("profile_us"), "pindah profil Crypto / IDX / US"},
			{"j / k", "scroll satu baris"},
			{"pgup / pgdn", "scroll satu layar"},
			{"g / G", "ke atas / ke bawah"},
			{"esc", "tutup overlay / kembali ke laporan"},
			{m.keys.Primary("quit"), "keluar"},
		}},
		{"Leader (" + m.keys.Primary("leader") + ")", [][2]string{
			{m.keys.Primary("open"), "buka simbol (tab baru)"},
			{m.keys.Primary("close"), "tutup tab aktif"},
			{m.keys.Primary("profile"), "pindah profil (toggle)"},
			{m.keys.Primary("sidebar"), "toggle sidebar"},
			{m.keys.Primary("refresh"), "refresh laporan"},
			{m.keys.Primary("cache"), "lihat status cache"},
			{m.keys.Primary("export"), "ekspor laporan aktif ke JSON"},
			{m.keys.Primary("focus_left") + " / " + m.keys.Primary("focus_right"), "fokus pane laporan / sidebar"},
			{m.keys.Primary("quit"), "keluar"},
		}},
		{"Tampilan", [][2]string{
			{"ctrl+p → tema", "pilih tema (preview langsung)"},
			{"ctrl+p → chart days", "jumlah candle grafik (10–365)"},
			{"ctrl+p → supported", "buka Saweria di browser (traktir kopi)"},
			{"--theme NAMA", "tema awal; lihat --list-themes"},
			{"--plain / --json", "mode non-TUI"},
			{"--no-color", "monokrom"},
			{"--ascii", "border dan chart ASCII"},
			{"--mouse", "aktifkan scroll roda mouse"},
		}},
	}

	inner := areaW - 10
	if inner > 66 {
		inner = 66
	}
	if inner < 30 {
		inner = 30
	}

	var lines []string
	for gi, g := range groups {
		if gi > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, m.theme.Accent.Bold(true).Render(g.title))
		for _, row := range g.rows {
			key := m.theme.Text.Render(row[0])
			gap := 18 - len(row[0])
			if gap < 2 {
				gap = 2
			}
			lines = append(lines, "  "+key+strings.Repeat(" ", gap)+m.theme.Muted.Render(row[1]))
		}
	}
	lines = append(lines, "", m.theme.Muted.Render("v"+version.Version+" · data Indodax/Yahoo · esc untuk menutup"))

	maxH := areaH - 4
	if maxH < 6 {
		maxH = 6
	}
	if len(lines) > maxH {
		lines = lines[:maxH]
	}
	return drawBox("bantuan", lines, inner+2, len(lines)+2, m.theme.BorderFocus, m.theme.Accent.Bold(true), m.theme.ASCII)
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Compile-time guard: Model memenuhi tea.Model.
var _ tea.Model = (*Model)(nil)
