package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampScroll()
		if m.help {
			m.helpScrollBy(0)
		}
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
			k := msg.String()
			switch {
			case k == "esc" || k == "q" || k == "enter" || k == " " ||
				m.keys.Has("help", k):
				m.help = false
				m.helpScroll = 0
			case k == "j" || k == "down":
				m.helpScrollBy(1)
			case k == "k" || k == "up":
				m.helpScrollBy(-1)
			case k == "pgdown" || k == "ctrl+f":
				m.helpScrollBy(m.helpPageSize())
			case k == "pgup" || k == "ctrl+b":
				m.helpScrollBy(-m.helpPageSize())
			case k == "g" || k == "home":
				m.helpScroll = 0
			case k == "G" || k == "end":
				m.helpScroll = m.helpMaxScroll()
			}
			return m, nil
		}
		return m.handleKey(msg)
	case tea.MouseMsg:
		delta := 0
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			delta = -3
		case tea.MouseButtonWheelDown:
			delta = 3
		}
		if m.help {
			m.helpScrollBy(delta)
		} else if delta != 0 {
			m.scrollBy(delta)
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
		m.helpScroll = 0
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
