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

// themeSpec adalah satu entri registry tema.
type themeSpec struct {
	Name  string // kunci untuk --theme dan config
	Label string // nama tampilan di picker
	Dark  bool
	Mono  bool

	Accent, Muted, Text      string
	Border, Focus, TabBg     string
	Up, Down, Warn, StatusBg string
}

// ThemeInfo adalah ringkasan tema untuk picker dan --list-themes.
type ThemeInfo struct {
	Name  string
	Label string
	Dark  bool
	Mono  bool
}

var themeRegistry = []themeSpec{
	{
		Name: "dark", Label: "Tokyo Night", Dark: true,
		Accent: "#7AA2F7", Muted: "#898E99", Text: "#C0CAF5",
		Border: "#2A2F3A", Focus: "#7AA2F7", TabBg: "#24283B",
		Up: "#9ECE6A", Down: "#F7768E", Warn: "#E0AF68", StatusBg: "#1F2335",
	},
	{
		Name: "light", Label: "Light", Dark: false,
		Accent: "#2A64D4", Muted: "#626976", Text: "#1F2430",
		Border: "#C9D1DC", Focus: "#2A64D4", TabBg: "#DCE7FF",
		Up: "#0B7954", Down: "#BC3D3D", Warn: "#AD5009", StatusBg: "#E9EEF6",
	},
	{
		Name: "catppuccin", Label: "Catppuccin Mocha", Dark: true,
		Accent: "#89B4FA", Muted: "#7F849C", Text: "#CDD6F4",
		Border: "#313244", Focus: "#89B4FA", TabBg: "#313244",
		Up: "#A6E3A1", Down: "#F38BA8", Warn: "#F9E2AF", StatusBg: "#181825",
	},
	{
		Name: "gruvbox", Label: "Gruvbox Dark", Dark: true,
		Accent: "#83A598", Muted: "#9D8F82", Text: "#EBDBB2",
		Border: "#3C3836", Focus: "#FABD2F", TabBg: "#3C3836",
		Up: "#B8BB26", Down: "#FB5844", Warn: "#FABD2F", StatusBg: "#282828",
	},
	{
		Name: "nord", Label: "Nord", Dark: true,
		Accent: "#88C0D0", Muted: "#95A0B4", Text: "#D8DEE9",
		Border: "#3B4252", Focus: "#88C0D0", TabBg: "#3B4252",
		Up: "#A3BE8C", Down: "#D18D94", Warn: "#EBCB8B", StatusBg: "#2E3440",
	},
	{
		Name: "dracula", Label: "Dracula", Dark: true,
		Accent: "#BD93F9", Muted: "#8894BA", Text: "#F8F8F2",
		Border: "#44475A", Focus: "#8BE9FD", TabBg: "#44475A",
		Up: "#50FA7B", Down: "#FF5555", Warn: "#F1FA8C", StatusBg: "#282A36",
	},
	{
		Name: "onedark", Label: "One Dark", Dark: true,
		Accent: "#61AFEF", Muted: "#8A8F98", Text: "#ABB2BF",
		Border: "#3E4451", Focus: "#61AFEF", TabBg: "#2C313A",
		Up: "#98C379", Down: "#E06C75", Warn: "#E5C07B", StatusBg: "#21252B",
	},
	{
		Name: "solarized", Label: "Solarized Dark", Dark: true,
		Accent: "#3C97D7", Muted: "#7A8C93", Text: "#839496",
		Border: "#073642", Focus: "#2AA198", TabBg: "#073642",
		Up: "#859900", Down: "#E56765", Warn: "#B58900", StatusBg: "#002B36",
	},
	{
		Name: "github", Label: "GitHub Light", Dark: false,
		Accent: "#0969DA", Muted: "#57606A", Text: "#24292F",
		Border: "#D0D7DE", Focus: "#0969DA", TabBg: "#DDF4FF",
		Up: "#1A7F37", Down: "#CF222E", Warn: "#9A6700", StatusBg: "#F6F8FA",
	},
	{
		Name: "mono", Label: "Monochrome", Dark: true, Mono: true,
	},
}

// Themes mengembalikan daftar tema untuk picker dan --list-themes.
func Themes() []ThemeInfo {
	out := make([]ThemeInfo, 0, len(themeRegistry))
	for _, s := range themeRegistry {
		out = append(out, ThemeInfo{Name: s.Name, Label: s.Label, Dark: s.Dark, Mono: s.Mono})
	}
	return out
}

func lookupTheme(name string) (themeSpec, bool) {
	for _, s := range themeRegistry {
		if s.Name == name {
			return s, true
		}
	}
	return themeSpec{}, false
}

// NewTheme membangun palet dari registry. Nama tak dikenal jatuh ke "dark"
// supaya config lama atau salah ketik tidak membuat TUI gagal start.
func NewTheme(name string, noColor, ascii bool) Theme {
	spec, ok := lookupTheme(name)
	if !ok {
		spec, _ = lookupTheme("dark")
	}
	t := Theme{Name: spec.Name, Dark: spec.Dark, NoColor: noColor || spec.Mono, ASCII: ascii}
	if t.NoColor {
		return t
	}

	t.Accent = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Accent))
	t.Muted = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Muted))
	t.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Text))
	t.Border = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Border))
	t.BorderFocus = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Focus))
	t.TabActive = lipgloss.NewStyle().
		Background(lipgloss.Color(spec.TabBg)).
		Foreground(lipgloss.Color(spec.Accent)).
		Bold(true)
	t.TabIdle = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Muted))
	t.StatusBar = lipgloss.NewStyle().
		Background(lipgloss.Color(spec.StatusBg)).
		Foreground(lipgloss.Color(spec.Text))
	t.StatusHint = lipgloss.NewStyle().
		Background(lipgloss.Color(spec.StatusBg)).
		Foreground(lipgloss.Color(spec.Muted))
	t.Up = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Up))
	t.Down = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Down))
	t.Warn = lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Warn)).Bold(true)

	t.Report = render.Styles{
		Enabled: true,
		Title:   lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Text)).Bold(true),
		Dim:     lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Muted)),
		Up:      lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Up)),
		Down:    lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Down)),
		Accent:  lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Accent)),
		Warn:    lipgloss.NewStyle().Foreground(lipgloss.Color(spec.Warn)),
	}
	return t
}
