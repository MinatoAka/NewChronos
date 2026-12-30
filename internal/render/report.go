// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
//
// Renderer tidak tahu lebar layar selain Options.Width. Semua pemotongan dan
// penyesuaian chart terjadi di sini, jadi pane TUI tidak perlu memotong paksa.
package render

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// Styles adalah set gaya opsional. Enabled=false menghasilkan teks polos.
type Styles struct {
	Enabled bool
	Title   lipgloss.Style
	Dim     lipgloss.Style
	Up      lipgloss.Style
	Down    lipgloss.Style
	Accent  lipgloss.Style
	Warn    lipgloss.Style
}

// Options mengatur lebar dan tampilan laporan.
type Options struct {
	Width  int
	Styles Styles
	ASCII  bool
	// HideSeasonGraph menyembunyikan grafik seasonality (lencana winrate
	// bulanan dan donat ringkasan). Tabel tetap tampil sebagai teks,
	// termasuk kolom win. TUI memakainya saat sidebar aktif supaya pane
	// laporan tidak penuh grafik.
	HideSeasonGraph bool
	// HideDupMeta menyembunyikan hanya item meta yang sudah tampil di
	// TUI (sumber & adjusted di footer, cache di blok sidebar) dari baris
	// meta di bawah judul simbol. Profil dan asof tetap tampil supaya
	// bagian atas laporan tidak terlalu pendek. Mode --plain tidak punya
	// footer, jadi semua item tetap tampil di sana.
	HideDupMeta bool
	// Title menimpa baris judul pertama laporan (default symbol).
	// TUI memakainya untuk menampilkan nama lengkap saham di dalam
	// laporan, sementara header atas dan mode --plain tetap symbol.
	Title string
}

func (o Options) width() int {
	if o.Width < 24 {
		return 24
	}
	return o.Width
}

func (o Options) st(style lipgloss.Style, v string) string {
	if !o.Styles.Enabled {
		return v
	}
	return style.Render(v)
}

func (o Options) upDown(v float64) lipgloss.Style {
	if v < 0 {
		return o.Styles.Down
	}
	return o.Styles.Up
}

func (o Options) reason(given, fallback string) string {
	if given != "" {
		return given
	}
	return fallback
}

// quoteOf mengembalikan quote simbol laporan; simbol lama tanpa Quote
// dianggap IDR supaya laporan yang tersimpan tidak berubah tampilannya.
func quoteOf(r report.Report) string {
	if r.Symbol.Quote == "" {
		return market.QuoteIDR
	}
	return r.Symbol.Quote
}

// Lines menghasilkan laporan sebagai baris-baris tanpa newline.
func Lines(r report.Report, o Options) []string {
	w := o.width()
	var out []string

	// Default judul laporan memakai nama resmi bila sumber
	// menyediakannya (DisplayName); TUI bisa menimpanya dengan nama
	// katalog untuk simbol yang belum punya nama resmi.
	title := r.Symbol.DisplayName()
	if o.Title != "" {
		title = o.Title
	}
	out = append(out, o.st(o.Styles.Title, title))
	meta := []string{}
	if !o.HideDupMeta {
		meta = append(meta, r.Source)
	}
	meta = append(meta, "profil "+r.Profile)
	if !o.HideDupMeta {
		meta = append(meta, "cache "+report.FormatDuration(r.CacheAge))
		if r.Adjusted {
			meta = append(meta, "adjusted yes")
		} else {
			meta = append(meta, "adjusted no")
		}
	}
	if r.AsOf != "" {
		meta = append(meta, r.AsOf)
	}
	out = append(out, wrapParts(meta, w, o.Styles.Dim, o.Styles.Enabled)...)

	price := o.st(o.Styles.Title, MoneyQuote(r.Close, quoteOf(r)))
	move := Pct(r.ChangePct, true)
	out = append(out, price+"  "+o.st(o.upDown(r.ChangePct), "("+move+")"))
	out = append(out, "")

	out = append(out, o.chartLines(r, w)...)
	out = append(out, "")
	out = append(out, o.smaLines(r, w)...)
	out = append(out, o.emaLines(r, w)...)
	out = append(out, o.crossLines(r, w)...)
	out = append(out, "")

	out = append(out, o.srLines(r, w)...)
	out = append(out, "")

	out = append(out, o.seasonLines(r, w)...)

	if len(r.Notes) > 0 {
		out = append(out, "")
		out = append(out, o.st(o.Styles.Dim, "catatan:"))
		for _, n := range r.Notes {
			for i, ln := range wrapText(n, w-6) {
				prefix := "    "
				if i == 0 {
					prefix = "  - "
				}
				out = append(out, prefix+o.st(o.Styles.Dim, ln))
			}
		}
	}
	if o.ASCII {
		out = asciiFold(out)
	}
	return out
}

// String menggabungkan Lines dengan newline.
func String(r report.Report, o Options) string {
	return strings.Join(Lines(r, o), "\n")
}
