package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
)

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

// minStatusHintsWidth adalah lebar minimum agar hint kanan footer
// (help/cmd/leader) tetap terbaca tanpa mendesak isi kiri.
const minStatusHintsWidth = 58

// compactKey meringkas binding ctrl+<huruf> menjadi ^X ala footer lama;
// binding lain dibiarkan apa adanya.
func compactKey(k string) string {
	if strings.HasPrefix(k, "ctrl+") && len(k) == len("ctrl+")+1 {
		return "^" + strings.ToUpper(k[len("ctrl+"):])
	}
	return k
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

	// Footer kanan memakai bentuk ringkas ala versi lama (^P/^X) supaya
	// muat di layar sempit; override keybind tetap dihormati.
	right := ""
	if w >= minStatusHintsWidth {
		right = m.theme.Muted.Render(fmt.Sprintf("%s help  %s cmd  %s leader ",
			m.keys.Primary("help"),
			compactKey(m.keys.Primary("palette")),
			compactKey(m.keys.Primary("leader"))))
		if ansi.StringWidth(right) > w-9 {
			right = ""
		}
	}

	leftW, rightW := ansi.StringWidth(left), ansi.StringWidth(right)
	if rightW > 0 && leftW+rightW > w {
		// Hint kanan dipertahankan; sisi kiri yang dipotong supaya
		// perilaku footer seragam antar profil.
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
