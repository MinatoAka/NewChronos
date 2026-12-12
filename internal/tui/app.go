// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"context"
	"encoding/json"
	"fmt"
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
	Loader  Loader
	Now     func() time.Time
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
	// CacheTTLs menimpa TTL per pasar untuk deteksi stale tab lintas pasar.
	CacheTTLs map[market.Market]time.Duration
	// Market menentukan parser simbol (crypto/idx). Kosong berarti crypto.
	Market market.Market
	// NoPersist mematikan penulisan daftar simbol ke config.json (dipakai
	// saat pasar berasal dari flag sesi, bukan dari file config).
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
	noPersist     bool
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
		width:       80,
		height:      24,
		theme:       NewTheme(opts.Theme, opts.NoColor, opts.ASCII),
		noColor:     opts.NoColor,
		ascii:       opts.ASCII,
		keys:        keys,
		loader:      opts.Loader,
		spin:        newSpinner(),
		sidebar:     true,
		pal:         newPalette(),
		prompt:      newPrompt(mkt),
		daysPrompt:  newDaysPrompt(),
		themePick:   newThemePicker(),
		now:         now,
		configPath:  opts.ConfigPath,
		profileName: opts.Profile,
		chartDays:   opts.ChartDays,
		cacheTTL:    opts.CacheTTL,
		cacheTTLs:   opts.CacheTTLs,
		market:      mkt,
		noPersist:   opts.NoPersist,
	}

	symbols := opts.Symbols
	if len(symbols) == 0 {
		symbols = market.DefaultSymbols(mkt)
	}
	for _, raw := range symbols {
		sym, err := market.ParseFor(mkt, raw)
		if err != nil || sym.Market != mkt {
			continue
		}
		t := tab{sym: sym, loading: m.loader != nil}
		if m.loader == nil {
			t.rep = report.Dummy(sym, now())
			t.ready = true
			t.loading = false
		}
		m.tabs = append(m.tabs, t)
	}
	if len(m.tabs) == 0 {
		defaults := market.DefaultSymbols(mkt)
		if len(defaults) == 0 {
			defaults = market.DefaultSymbols(market.Crypto)
			m.market = market.Crypto
		}
		sym, _ := market.ParseFor(m.market, defaults[0])
		t := tab{sym: sym, rep: report.Dummy(sym, now()), ready: true}
		m.tabs = append(m.tabs, t)
	}
	if m.loader != nil {
		m.addLog(fmt.Sprintf("mulai · %d tab, memuat data", len(m.tabs)))
	} else {
		m.addLog(fmt.Sprintf("mulai · %d tab dummy", len(m.tabs)))
	}
	return m
}

// Init memuat semua tab yang belum siap secara paralel.
func (m *Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.tabs {
		if m.loader != nil && !m.tabs[i].ready {
			cmds = append(cmds, m.loadTab(i, false))
		}
	}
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
			return m, m.prompt.show()
		case m.keys.Has("close", k):
			return m, m.closeTab()
		case m.keys.Has("sidebar", k):
			m.sidebar = !m.sidebar
			m.addLog("sidebar " + onOff(m.sidebar))
			return m, nil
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

// parsePromptSymbol menafsirkan input form "Buka simbol". Bentuk eksplisit
// selalu menang lintas pasar (BBCA.JK di sesi kripto, BTC/USDT di sesi saham);
// ticker polos mengikuti pasar sesi.
func parsePromptSymbol(session market.Market, raw string) (market.Symbol, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	if market.LooksIDX(v) {
		return market.ParseFor(market.IDX, v)
	}
	if strings.Contains(v, "/") || strings.HasSuffix(v, market.QuoteUSDT) || strings.HasSuffix(v, market.QuoteIDR) {
		return market.ParseFor(market.Crypto, v)
	}
	return market.ParseFor(session, raw)
}

func (m *Model) updatePrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.prompt.hide()
		return m, nil
	case "enter":
		raw := strings.TrimSpace(m.prompt.input.Value())
		m.prompt.hide()
		if raw == "" {
			return m, nil
		}
		sym, err := parsePromptSymbol(m.market, raw)
		if err != nil {
			return m, m.setFlash(err.Error(), true)
		}
		return m, m.openSymbol(sym)
	}
	var cmd tea.Cmd
	m.prompt.input, cmd = m.prompt.input.Update(msg)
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
		if m.configPath != "" {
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
		return m.prompt.show()
	case "close":
		return m.closeTab()
	case "next":
		m.cycleTab(1)
	case "prev":
		m.cycleTab(-1)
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
	case "help":
		m.help = true
	}
	return nil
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
	if m.configPath != "" {
		if err := config.SetChartDays(m.configPath, m.profileName, n); err != nil {
			m.addLog("chart days tidak disimpan: " + err.Error())
		}
	}
	m.addLog(fmt.Sprintf("chart days: %d", n))
	cmds = append(cmds, m.setFlash(fmt.Sprintf("chart %d candle", n), false))
	return tea.Batch(cmds...)
}

func (m *Model) openSymbol(sym market.Symbol) tea.Cmd {
	for i, t := range m.tabs {
		if t.sym.Native == sym.Native {
			m.active = i
			m.focus = focusReport
			return m.setFlash("tab "+sym.String()+" sudah terbuka", false)
		}
	}
	t := tab{sym: sym, loading: m.loader != nil}
	if m.loader == nil {
		t.rep = report.Dummy(sym, m.now())
		t.ready = true
		t.loading = false
	}
	m.tabs = append(m.tabs, t)
	m.active = len(m.tabs) - 1
	m.focus = focusReport
	m.addLog("buka " + sym.String())
	if m.configPath != "" {
		if m.noPersist {
			m.addLog("simbol tidak disimpan: pasar dari --market")
		} else if err := config.MergeSymbolsFor(m.configPath, m.market, m.tabSymbols()); err != nil {
			m.addLog("simbol tidak disimpan: " + err.Error())
		}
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
	if len(m.tabs) <= 1 {
		return m.setFlash("tab terakhir tidak bisa ditutup", true)
	}
	closed := m.tabs[m.active].sym
	name := closed.String()
	if m.tabs[m.active].cancel != nil {
		m.tabs[m.active].cancel()
	}
	m.tabs = append(m.tabs[:m.active], m.tabs[m.active+1:]...)
	if m.active >= len(m.tabs) {
		m.active = len(m.tabs) - 1
	}
	m.addLog("tutup " + name)
	if m.configPath != "" && !m.noPersist && closed.Market == m.market {
		if err := config.RemoveSymbolFor(m.configPath, m.market, closed.Canonical()); err != nil {
			m.addLog("simbol tidak dihapus dari config: " + err.Error())
		}
	}
	return m.setFlash("tab "+name+" ditutup", false)
}

func (m *Model) cycleTab(delta int) {
	if len(m.tabs) == 0 {
		return
	}
	m.active = (m.active + delta + len(m.tabs)) % len(m.tabs)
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

// tabSymbols mengembalikan simbol tab sepasar sesi dalam bentuk kanonik
// (BTC/IDR untuk kripto, BBCA.JK untuk saham), dipakai untuk menyimpan
// daftar simbol. Tab lintas pasar bersifat sesi-saja dan tidak ikut ditulis,
// supaya config tidak tercampur pasar.
func (m *Model) tabSymbols() []string {
	out := make([]string, 0, len(m.tabs))
	for _, t := range m.tabs {
		if t.sym.Market == m.market {
			out = append(out, t.sym.Canonical())
		}
	}
	return out
}

func (m *Model) activeTab() *tab {
	if len(m.tabs) == 0 {
		return nil
	}
	if m.active < 0 || m.active >= len(m.tabs) {
		m.active = 0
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
	line := m.theme.Accent.Bold(true).Render(mark+" NewChronos") + m.theme.Muted.Render(" v1")
	for i, t := range m.tabs {
		label := " " + t.sym.String() + " "
		if i == m.active {
			if m.theme.NoColor || m.theme.ASCII {
				label = " [" + t.sym.String() + "] "
			}
			line += m.theme.TabActive.Render(label)
		} else {
			line += m.theme.TabIdle.Render(label)
		}
		if i < len(m.tabs)-1 {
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
	if leftW+rightW > w {
		right = ""
		rightW = 0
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
	if len(m.tabs) == 0 {
		return drawBox("laporan", []string{"", "  belum ada tab · ctrl+p → Buka simbol…"},
			mainW, bodyH, m.theme.Border, m.theme.Muted, m.theme.ASCII)
	}

	t := m.activeTab()
	mainBorder := m.theme.Border
	if m.focus == focusReport {
		mainBorder = m.theme.BorderFocus
	}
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

	ll := strings.Split(left, "\n")
	rr := strings.Split(right, "\n")
	for i := range ll {
		if i < len(rr) {
			ll[i] += " " + rr[i]
		}
	}
	return strings.Join(ll, "\n")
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
	lines := render.Lines(t.rep, render.Options{
		Width:  width,
		Styles: m.theme.Report,
		ASCII:  m.theme.ASCII,
	})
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
	return render.Lines(t.rep, render.Options{
		Width:  mainW - 4,
		Styles: m.theme.Report,
		ASCII:  m.theme.ASCII,
	})
}

func (m *Model) metrics() (w, bodyH, mainW, sideW int) {
	w, h := m.termsize()
	bodyH = h - 2
	mainW, sideW = m.panes(w)
	return
}

func (m *Model) sidebarLines(width, height int) []string {
	out := m.sidebarContent(width)

	credit := "AKa Project™"
	if m.theme.ASCII {
		credit = "AKa Project(TM)"
	}
	footer := []string{
		m.theme.Muted.Render("v" + version.Version),
		m.theme.Muted.Render(credit),
	}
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
	out = append(out, m.theme.Muted.Render("TAB"))
	for i, t := range m.tabs {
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
		if spark := m.tabSparkline(&t, width-used-1); spark != "" {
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
			adj := "tidak"
			if t.rep.Adjusted {
				adj = "ya"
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

	if len(m.log) > 0 {
		out = append(out, "", m.theme.Muted.Render("LOG"))
		for _, l := range m.log {
			out = append(out, truncate(m.theme.Muted.Render("· "+l), width))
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
			{m.keys.Primary("next_tab") + " / " + m.keys.Primary("prev_tab"), "tab berikutnya / sebelumnya"},
			{"j / k", "scroll satu baris"},
			{"pgup / pgdn", "scroll satu layar"},
			{"g / G", "ke atas / ke bawah"},
			{"esc", "tutup overlay / kembali ke laporan"},
			{m.keys.Primary("quit"), "keluar"},
		}},
		{"Leader (" + m.keys.Primary("leader") + ")", [][2]string{
			{m.keys.Primary("open"), "buka simbol (tab baru)"},
			{m.keys.Primary("close"), "tutup tab aktif"},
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
	lines = append(lines, "", m.theme.Muted.Render("v1 · data Indodax · esc untuk menutup"))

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
