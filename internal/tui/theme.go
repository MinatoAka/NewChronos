package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/render"
)

// Theme menyimpan semua gaya TUI. NoColor menghasilkan gaya kosong sehingga
// tidak ada escape sequence sama sekali.
type Theme struct {
	Name    string
	Dark    bool
	NoColor bool
	ASCII   bool

	Report render.Styles

	Accent      lipgloss.Style
	Muted       lipgloss.Style
	Text        lipgloss.Style
	Border      lipgloss.Style
	BorderFocus lipgloss.Style
	TabActive   lipgloss.Style
	TabIdle     lipgloss.Style
	StatusBar   lipgloss.Style
	StatusHint  lipgloss.Style
	Up          lipgloss.Style
	Down        lipgloss.Style
	Warn        lipgloss.Style
}

// NewTheme membangun palet gelap/terang. Nama selain "light" dianggap gelap.
func NewTheme(name string, noColor, ascii bool) Theme {
	t := Theme{Name: name, Dark: name != "light", NoColor: noColor, ASCII: ascii}
	if noColor {
		return t
	}

	var (
		accent, muted, text, border, focus, tabBg string
		up, down, warn, statusBg                  string
	)
	if t.Dark {
		accent, muted, text = "#7AA2F7", "#6B7280", "#C0CAF5"
		border, focus, tabBg = "#2A2F3A", "#7AA2F7", "#24283B"
		up, down, warn, statusBg = "#9ECE6A", "#F7768E", "#E0AF68", "#1F2335"
	} else {
		accent, muted, text = "#2F6FEB", "#6B7280", "#1F2430"
		border, focus, tabBg = "#C9D1DC", "#2F6FEB", "#DCE7FF"
		up, down, warn, statusBg = "#0E9F6E", "#D64545", "#B45309", "#E9EEF6"
	}

	t.Accent = lipgloss.NewStyle().Foreground(lipgloss.Color(accent))
	t.Muted = lipgloss.NewStyle().Foreground(lipgloss.Color(muted))
	t.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(text))
	t.Border = lipgloss.NewStyle().Foreground(lipgloss.Color(border))
	t.BorderFocus = lipgloss.NewStyle().Foreground(lipgloss.Color(focus))
	t.TabActive = lipgloss.NewStyle().
		Background(lipgloss.Color(tabBg)).
		Foreground(lipgloss.Color(accent)).
		Bold(true)
	t.TabIdle = lipgloss.NewStyle().Foreground(lipgloss.Color(muted))
	t.StatusBar = lipgloss.NewStyle().
		Background(lipgloss.Color(statusBg)).
		Foreground(lipgloss.Color(text))
	t.StatusHint = lipgloss.NewStyle().
		Background(lipgloss.Color(statusBg)).
		Foreground(lipgloss.Color(muted))
	t.Up = lipgloss.NewStyle().Foreground(lipgloss.Color(up))
	t.Down = lipgloss.NewStyle().Foreground(lipgloss.Color(down))
	t.Warn = lipgloss.NewStyle().Foreground(lipgloss.Color(warn)).Bold(true)

	t.Report = render.DefaultStyles(t.Dark)
	return t
}
