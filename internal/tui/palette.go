package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/keymap"
	"github.com/MinatoAka/NewChronos/internal/market"
)

type paletteItem struct {
	id    string
	label string
	hint  string
}

// paletteItems menyusun item palette dengan hint shortcut dari keymap
// aktif, supaya tulisannya seragam (mis. "ctrl+x n", bukan "^X n") dan
// tetap benar saat binding di-override lewat config.json.
func paletteItems(keys keymap.Map) []paletteItem {
	if len(keys) == 0 {
		keys = keymap.Default()
	}
	leaderCombo := func(action string) string {
		if lead := keys.Primary("leader"); lead != "" {
			return lead + " " + keys.Primary(action)
		}
		return keys.Primary(action)
	}
	return []paletteItem{
		{"open", "Buka simbol…", leaderCombo("open")},
		{"close", "Tutup tab", leaderCombo("close")},
		{"next", "Tab berikutnya", keys.Primary("next_tab")},
		{"prev", "Tab sebelumnya", keys.Primary("prev_tab")},
		{"profile_crypto", "Profil Crypto (Indodax)", keys.Primary("profile_crypto")},
		{"profile_stock", "Profil IDX (Yahoo)", keys.Primary("profile_stock")},
		{"profile_us", "Profil US/Yahoo universal", keys.Primary("profile_us")},
		{"profile", "Profil berikutnya", leaderCombo("profile")},
		{"refresh", "Refresh laporan", leaderCombo("refresh")},
		{"sidebar", "Toggle sidebar", leaderCombo("sidebar")},
		{"cache", "Lihat cache", leaderCombo("cache")},
		{"export", "Ekspor JSON", leaderCombo("export")},
		{"export_csv", "Ekspor CSV", ""},
		{"chartdays", "Chart days…", ""},
		{"theme", "Ganti tema", ""},
		{"saweria", "Supported (Traktir Kopi)", ""},
		{"help", "Bantuan", keys.Primary("help")},
		{"quit", "Keluar", keys.Primary("quit")},
	}
}

type palette struct {
	open     bool
	input    textinput.Model
	all      []paletteItem
	filtered []paletteItem
	cursor   int
}

func newPalette(keys keymap.Map) palette {
	in := textinput.New()
	in.Placeholder = "cari perintah…"
	in.Prompt = "› "
	in.CharLimit = 40
	in.Width = 30
	p := palette{all: paletteItems(keys)}
	p.input = in
	p.refilter()
	return p
}

// show membuka palette dengan filter kosong.
func (p *palette) show() tea.Cmd {
	p.open = true
	p.input.SetValue("")
	p.cursor = 0
	p.input.Focus()
	p.refilter()
	return textinput.Blink
}

func (p *palette) hide() {
	p.open = false
	p.input.Blur()
}

func (p *palette) refilter() {
	q := strings.ToLower(strings.TrimSpace(p.input.Value()))
	p.filtered = p.filtered[:0]
	for _, it := range p.all {
		// id ikut dicari supaya item seperti "Supported (Traktir Kopi)"
		// tetap ketemu saat pengguna mengetik nama layanannya ("saweria").
		if q == "" || strings.Contains(strings.ToLower(it.label), q) ||
			strings.Contains(strings.ToLower(it.hint), q) ||
			strings.Contains(it.id, q) {
			p.filtered = append(p.filtered, it)
		}
	}
	if p.cursor >= len(p.filtered) {
		p.cursor = len(p.filtered) - 1
	}
	if p.cursor < 0 {
		p.cursor = 0
	}
}

func (p *palette) move(delta int) {
	if len(p.filtered) == 0 {
		return
	}
	p.cursor = (p.cursor + delta + len(p.filtered)) % len(p.filtered)
}

func (p *palette) selected() (paletteItem, bool) {
	if p.cursor < 0 || p.cursor >= len(p.filtered) {
		return paletteItem{}, false
	}
	return p.filtered[p.cursor], true
}

func (p *palette) view(t Theme, areaW, areaH int) string {
	inner := areaW - 10
	if inner > 52 {
		inner = 52
	}
	if inner < 24 {
		inner = 24
	}
	p.input.Width = inner - 4

	lines := []string{p.input.View(), ""}
	if len(p.filtered) == 0 {
		lines = append(lines, t.Muted.Render("  tidak ada perintah cocok"))
	}

	const window = 8
	start := 0
	if p.cursor >= window {
		start = p.cursor - window + 1
	}
	end := start + window
	if end > len(p.filtered) {
		end = len(p.filtered)
	}
	for i := start; i < end; i++ {
		it := p.filtered[i]
		mark := "  "
		style := t.Text
		if i == p.cursor {
			mark = t.Accent.Render("▸ ")
			style = t.Accent.Bold(true)
		}
		if t.ASCII && i == p.cursor {
			mark = t.Accent.Render("> ")
		}
		// Pakai lebar tampilan, bukan len() byte: label berelipsis (…)
		// adalah 3 byte tapi 1 kolom, jadi shortcut sesudahnya tetap
		// sejajar di kolom yang sama dengan baris lain. Di lebar sempit
		// label dipotong supaya shortcut tidak ikut terpotong.
		labelPlain := it.label
		if it.hint != "" {
			avail := inner - 2 - 2 - 1 - ansi.StringWidth(it.hint)
			if avail >= 4 && ansi.StringWidth(labelPlain) > avail {
				labelPlain = ansi.Truncate(labelPlain, avail, "…")
			}
		}
		label := style.Render(labelPlain)
		hint := ""
		if it.hint != "" {
			hint = t.Muted.Render(it.hint)
		}
		gap := inner - 4 - ansi.StringWidth(labelPlain) - ansi.StringWidth(it.hint)
		if gap < 1 {
			gap = 1
		}
		lines = append(lines, mark+label+strings.Repeat(" ", gap)+hint)
	}
	if len(p.filtered) > 0 {
		lines = append(lines, "", t.Muted.Render("  ↑↓ pilih · enter jalankan · esc tutup"))
	}

	return drawBox("command palette", lines, inner+2, len(lines)+2, t.BorderFocus, t.Accent.Bold(true), t.ASCII)
}

// promptState dipakai untuk input teks satu baris (buka simbol, chart days).
// Khusus prompt simbol (suggest=true), daftar saran dari katalog
// per profil langsung tampil begitu prompt dibuka dan ikut tersaring
// setiap kali pengguna mengetik — nama orangnya juga bisa dicari,
// jadi pengguna tidak harus hafal ticker untuk memilih. Panah atas/
// bawah memindahkan pilihan; enter membuka saran terpilih, atau teks
// apa adanya kalau tidak ada saran yang cocok.
type promptState struct {
	open        bool
	label       string
	description string
	hint        string
	input       textinput.Model

	suggest  bool
	all      []symbolSuggestion
	filtered []symbolSuggestion
	cursor   int
}

func newPrompt(mkt market.Market) promptState {
	in := textinput.New()
	in.Placeholder = "BTC, eth/idr, btc/usdt"
	in.Prompt = "› "
	in.CharLimit = 24
	in.Width = 30

	desc := "Jalur Indodax. Ketik nama atau ticker, mis. bitcoin, btc/idr"
	switch mkt {
	case market.IDX:
		in.Placeholder = "bbca, telkom, goto…"
		desc = "Jalur Yahoo IDX. Ketik nama atau ticker, mis. bca, telkom"
	case market.US:
		in.Placeholder = "dow, apple, s&p, ^GSPC…"
		desc = "Jalur Yahoo universal. Ketik nama atau ticker, mis. dow, apple, ^DJI"
	}
	p := promptState{label: "Buka simbol", description: desc, input: in, suggest: true}
	p.all = symbolCatalog(mkt)
	p.refilterSuggestions()
	return p
}

// newDaysPrompt menyiapkan input angka untuk jumlah candle grafik harga.
func newDaysPrompt() promptState {
	in := textinput.New()
	in.Placeholder = "90"
	in.Prompt = "› "
	in.CharLimit = 4
	in.Width = 12
	return promptState{
		label:       "Chart days",
		description: "Jumlah candle grafik harga (10–365), berlaku untuk semua tab.",
		hint:        "enter terapkan · esc batal",
		input:       in,
	}
}

func (p *promptState) show() tea.Cmd {
	p.open = true
	p.input.SetValue("")
	p.input.Focus()
	p.cursor = 0
	p.refilterSuggestions()
	return textinput.Blink
}

// refilterSuggestions menghitung ulang daftar saran dari isi input
// saat ini. Dipanggil setiap kali teks berubah (dan juga saat enter,
// karena isi input bisa saja diubah langsung).
func (p *promptState) refilterSuggestions() {
	if !p.suggest {
		return
	}
	p.filtered = filterSuggestions(p.all, p.input.Value())
	p.cursor = 0
}

// refilterSuggestionsKeepCursor menghitung ulang daftar tanpa
// mengembalikan pilihan ke item pertama. Dipakai saat enter supaya
// saran yang dipilih pakai panah tidak hilang sesaat sebelum dibuka.
func (p *promptState) refilterSuggestionsKeepCursor() {
	if !p.suggest {
		return
	}
	p.filtered = filterSuggestions(p.all, p.input.Value())
	switch {
	case len(p.filtered) == 0:
		p.cursor = 0
	case p.cursor >= len(p.filtered):
		p.cursor = len(p.filtered) - 1
	case p.cursor < 0:
		p.cursor = 0
	}
}

func (p *promptState) moveSuggestion(delta int) {
	if len(p.filtered) == 0 {
		return
	}
	p.cursor = (p.cursor + delta + len(p.filtered)) % len(p.filtered)
}

func (p *promptState) selectedSuggestion() (symbolSuggestion, bool) {
	if p.cursor < 0 || p.cursor >= len(p.filtered) {
		return symbolSuggestion{}, false
	}
	return p.filtered[p.cursor], true
}

func (p *promptState) hide() {
	p.open = false
	p.input.Blur()
}

func (p *promptState) view(t Theme, areaW, areaH int) string {
	inner := areaW - 10
	if inner > 52 {
		inner = 52
	}
	if inner < 24 {
		inner = 24
	}
	p.input.Width = inner - 4

	desc := p.description
	if desc == "" {
		desc = "Masukkan simbol sesuai profil aktif."
	}
	hint := p.hint
	if hint == "" {
		if p.suggest {
			hint = "↑↓ pilih saran · enter buka · esc batal"
		} else {
			hint = "enter buka · esc batal"
		}
	}
	lines := []string{
		t.Muted.Render(ansi.Truncate(desc, inner-4, "…")),
		"",
		p.input.View(),
	}
	if p.suggest {
		lines = append(lines, "")
		if len(p.filtered) == 0 {
			lines = append(lines, t.Muted.Render("tidak ada saran cocok — enter tetap membuka teks apa adanya"))
		} else {
			lines = append(lines, t.Muted.Render(ansi.Truncate("saran — tidak perlu hafal ticker, pilih saja:", inner-4, "…")))
			// Jendela daftar dibatasi tinggi area supaya kotak muat
			// di terminal pendek; geser mengikuti pilihan.
			window := 8
			if room := areaH - 8; room < window {
				window = room
			}
			if window < 3 {
				window = 3
			}
			start := 0
			if p.cursor >= window {
				start = p.cursor - window + 1
			}
			end := start + window
			if end > len(p.filtered) {
				end = len(p.filtered)
			}
			for i := start; i < end; i++ {
				s := p.filtered[i]
				mark := "  "
				style := t.Text
				if i == p.cursor {
					mark = t.Accent.Render("▸ ")
					style = t.Accent.Bold(true)
				}
				if t.ASCII && i == p.cursor {
					mark = t.Accent.Render("> ")
				}
				plain := s.ticker
				if s.name != "" {
					plain += " · " + s.name
				}
				lines = append(lines, mark+style.Render(plain))
			}
		}
	}
	lines = append(lines, t.Muted.Render(ansi.Truncate(hint, inner-4, "…")))
	return drawBox(p.label, lines, inner+2, len(lines)+2, t.BorderFocus, t.Accent.Bold(true), t.ASCII)
}
