// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// Loader mengambil laporan untuk satu simbol. Implementasi produksi ada di
// package job; tes memakai stub.
type Loader interface {
	Load(ctx context.Context, sym market.Symbol, force bool) (report.Report, error)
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
	flash         string
	flashErr      bool
	flashSeq      int
	log           []string
	now           func() time.Time
	loadSeq       int
	spinActive    bool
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
	m := &Model{
		width:   80,
		height:  24,
		theme:   NewTheme(opts.Theme, opts.NoColor, opts.ASCII),
		loader:  opts.Loader,
		spin:    newSpinner(),
		sidebar: true,
		pal:     newPalette(),
		prompt:  newPrompt(),
		now:     now,
	}

	symbols := opts.Symbols
	if len(symbols) == 0 {
		symbols = []string{"BTC/IDR", "ETH/IDR", "SOL/IDR"}
	}
	for _, raw := range symbols {
		sym, err := market.Parse(raw)
		if err != nil {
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
		sym, _ := market.Parse("BTC/IDR")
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
		if m.help {
			switch msg.String() {
			case "esc", "?", "q", "enter", " ":
				m.help = false
			}
			return m, nil
		}
		return m.handleKey(msg)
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
		switch k {
		case "q":
			return m, tea.Quit
		case "n":
			return m, m.prompt.show()
		case "w":
			return m, m.closeTab()
		case "b":
			m.sidebar = !m.sidebar
			m.addLog("sidebar " + onOff(m.sidebar))
			return m, nil
		case "r":
			return m, m.refresh()
		case "c":
			return m, m.setFlash(m.cacheInfo(), false)
		case "e":
			return m, m.exportJSON()
		case "left":
			m.focus = focusReport
			return m, nil
		case "right":
			m.focus = focusSidebar
			return m, nil
		}
		return m, nil
	}

	switch k {
	case "ctrl+c":
		return m, tea.Quit
	case "ctrl+x":
		m.leader = true
		m.leaderSeq++
		seq := m.leaderSeq
		return m, tea.Tick(leaderTimeout, func(time.Time) tea.Msg { return leaderExpireMsg{seq} })
	case "ctrl+p":
		return m, m.pal.show()
	case "?":
		m.help = true
		return m, nil
	case "esc":
		m.focus = focusReport
		return m, nil
	case "tab", "ctrl+tab", "]":
		m.cycleTab(1)
		return m, nil
	case "shift+tab", "ctrl+shift+tab", "[":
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
		sym, err := market.Parse(raw)
		if err != nil {
			return m, m.setFlash(err.Error(), true)
		}
		return m, m.openSymbol(sym)
	}
	var cmd tea.Cmd
	m.prompt.input, cmd = m.prompt.input.Update(msg)
	return m, cmd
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
	case "theme":
		return m.toggleTheme()
	case "help":
		m.help = true
	}
	return nil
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
	name := m.tabs[m.active].sym.String()
	if m.tabs[m.active].cancel != nil {
		m.tabs[m.active].cancel()
	}
	m.tabs = append(m.tabs[:m.active], m.tabs[m.active+1:]...)
	if m.active >= len(m.tabs) {
		m.active = len(m.tabs) - 1
	}
	m.addLog("tutup " + name)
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

func (m *Model) toggleTheme() tea.Cmd {
	name := "light"
	if !m.theme.Dark {
		name = "dark"
	}
	m.theme = NewTheme(name, m.theme.NoColor, m.theme.ASCII)
	return m.setFlash("tema: "+name, false)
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
	case m.help:
		body = center(m.helpView(w, bodyH), w, bodyH)
	default:
		body = m.mainView(w, bodyH)
	}
	view := header + "\n" + body + "\n" + status
	if m.theme.ASCII {
		view = render.ASCIIString(view)
	}
	return view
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
	line := m.theme.Accent.Bold(true).Render(mark+" NewChronos") + m.theme.Muted.Render(" m1")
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
		right = m.theme.Muted.Render("? help  ^P cmd  ^X leader ")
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
	right := drawBox("simbol · cache", m.sidebarLines(sideW-4),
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

func (m *Model) sidebarLines(width int) []string {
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
		out = append(out, truncate(mark+style.Render(t.sym.String()), width))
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
			out = append(out,
				m.kv("sumber", t.rep.Source, width),
				m.kv("umur", report.FormatDuration(t.rep.CacheAge), width),
				m.kv("adjusted", adj, width),
			)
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
			{"ctrl+p", "command palette"},
			{"?", "tampilkan / tutup bantuan"},
			{"tab / shift+tab", "tab berikutnya / sebelumnya"},
			{"j / k", "scroll satu baris"},
			{"pgup / pgdn", "scroll satu layar"},
			{"g / G", "ke atas / ke bawah"},
			{"esc", "tutup overlay / kembali ke laporan"},
			{"ctrl+c", "keluar"},
		}},
		{"Leader (ctrl+x)", [][2]string{
			{"n", "buka simbol (tab baru)"},
			{"w", "tutup tab aktif"},
			{"b", "toggle sidebar"},
			{"r", "refresh laporan"},
			{"c", "lihat status cache"},
			{"e", "ekspor laporan aktif ke JSON"},
			{"← / →", "fokus pane laporan / sidebar"},
			{"q", "keluar"},
		}},
		{"Tampilan", [][2]string{
			{"--plain / --json", "mode non-TUI"},
			{"--no-color", "monokrom"},
			{"--ascii", "border dan chart ASCII"},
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
	lines = append(lines, "", m.theme.Muted.Render("M1 · data Indodax · esc untuk menutup"))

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
