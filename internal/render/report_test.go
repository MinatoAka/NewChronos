package render

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

var fixed = time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

func dummy(t *testing.T) report.Report {
	t.Helper()
	sym, err := market.Parse("BTC")
	if err != nil {
		t.Fatal(err)
	}
	return report.Dummy(sym, fixed)
}

func TestLinesFitWidth(t *testing.T) {
	rep := dummy(t)
	for _, w := range []int{24, 32, 40, 48, 60, 80, 100, 120} {
		for _, ascii := range []bool{false, true} {
			for _, ln := range Lines(rep, Options{Width: w, ASCII: ascii}) {
				if got := ansi.StringWidth(ln); got > w {
					t.Errorf("width=%d ascii=%v: %d kolom %q", w, ascii, got, ln)
				}
			}
		}
	}
}

func TestLinesHideDupMeta(t *testing.T) {
	rep := dummy(t)
	plain := String(rep, Options{Width: 100})
	if !strings.Contains(plain, "adjusted no") {
		t.Errorf("mode plain harus tetap menampilkan baris meta:\n%s", plain)
	}

	hidden := Lines(rep, Options{Width: 100, HideDupMeta: true})
	joined := strings.Join(hidden, "\n")
	if strings.Contains(joined, "adjusted") || strings.Contains(joined, "cache 2m") ||
		strings.Contains(joined, "profil ") {
		t.Errorf("HideDupMeta masih menampilkan item yang sudah ada di footer/sidebar:\n%s", joined)
	}
	// Sumber dan asof bukan duplikasi footer, jadi tetap tampil supaya
	// bagian atas laporan tidak terlalu pendek.
	if !strings.Contains(joined, rep.Source) || !strings.Contains(joined, rep.AsOf) {
		t.Errorf("HideDupMeta membuang sumber/asof yang bukan duplikasi:\n%s", joined)
	}
}

// TestLinesTitleUsesOfficialName memastikan judul pertama laporan
// memakai nama resmi dari sumber bila tersedia; override Title
// (jalur katalog TUI) tetap menang bila diberikan.
func TestLinesTitleUsesOfficialName(t *testing.T) {
	sym, err := market.ParseFor(market.IDX, "BBCA.JK")
	if err != nil {
		t.Fatal(err)
	}
	rep := report.Dummy(sym, fixed)
	if got := Lines(rep, Options{Width: 100})[0]; got != "BBCA" {
		t.Fatalf("tanpa nama resmi judul = %q, mau BBCA", got)
	}

	rep.Symbol.Name = "Bank Central Asia Tbk."
	if got, want := Lines(rep, Options{Width: 100})[0], "Bank Central Asia Tbk. (BBCA)"; got != want {
		t.Errorf("judul dengan nama resmi = %q, mau %q", got, want)
	}
	if got, want := Lines(rep, Options{Width: 100, Title: "Bank BCA (BBCA)"})[0], "Bank BCA (BBCA)"; got != want {
		t.Errorf("override Title harus menang: %q, mau %q", got, want)
	}
}

func TestASCIIOutputIsPureASCII(t *testing.T) {
	rep := dummy(t)
	for _, w := range []int{40, 80, 120} {
		out := String(rep, Options{Width: w, ASCII: true})
		for _, r := range out {
			if r == '\n' {
				continue
			}
			if r > 127 {
				t.Fatalf("width=%d: karakter non-ASCII %q di output", w, r)
			}
		}
	}
}

func TestBlocksDegrade(t *testing.T) {
	rep := dummy(t)
	rep.SMA = nil
	rep.EMA = nil
	rep.SR = nil
	rep.Season = nil
	rep.Insight = report.Insight{}
	out := String(rep, Options{Width: 80})
	for _, want := range []string{
		"SMA n/a",
		"EMA n/a",
		"Cross —",
		"S&R mingguan",
		"n/a (butuh >=10 minggu)",
		"Seasonality",
		"n/a (butuh >=365 candle)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output tidak memuat %q:\n%s", want, out)
		}
	}
}

func TestMoneyAndPct(t *testing.T) {
	money := map[float64]string{
		1_512_000: "1.512.000",
		28_450:    "28.450",
		0.000012:  "0,000012",
		-1_000:    "-1.000",
	}
	for in, want := range money {
		if got := Money(in); got != want {
			t.Errorf("Money(%v) = %q, mau %q", in, got, want)
		}
	}
	pct := map[float64]string{
		2.26:  "+2,3%",
		-2.24: "-2,2%",
		0:     "0,0%",
	}
	for in, want := range pct {
		if got := Pct(in, true); got != want {
			t.Errorf("Pct(%v) = %q, mau %q", in, got, want)
		}
	}
}

func TestNoStylesMeansNoEscapes(t *testing.T) {
	out := String(dummy(t), Options{Width: 80})
	if strings.ContainsRune(out, 0x1b) {
		t.Fatal("output polos tidak boleh mengandung escape ANSI")
	}
	if !utf8.ValidString(out) {
		t.Fatal("output bukan UTF-8 valid")
	}
}

func TestSeasonOrderedByMean(t *testing.T) {
	out := String(dummy(t), Options{Width: 90})
	iDes := strings.Index(out, "Jan")
	iNov := strings.Index(out, "Nov")
	if iDes < 0 || iNov < 0 {
		t.Fatal("bulan tidak ditemukan di laporan")
	}
	if iDes > iNov {
		t.Errorf("seasonality harus urut mean menurun (Jan sebelum Nov)")
	}
}

func TestASCIIStringCoversNotes(t *testing.T) {
	in := "⚠ sumber gagal — M2–M4 · x"
	got := ASCIIString(in)
	for _, r := range got {
		if r > 127 {
			t.Fatalf("ASCIIString(%q) = %q masih memuat %q", in, got, r)
		}
	}
	if got != "! sumber gagal - M2-M4 - x" {
		t.Errorf("ASCIIString = %q", got)
	}
}

func TestSRPriceLineInOrder(t *testing.T) {
	rep := dummy(t)
	rep.Close = 100
	rep.SR = &report.SRBlock{
		Weeks: 52, TolerancePct: 0.5,
		Levels: []report.SRLevel{
			{Price: 120, Label: "R1", DistancePct: 20},
			{Price: 80, Label: "S1", DistancePct: -20},
			{Price: 70, Label: "S2", DistancePct: -30},
		},
	}
	rep.SRReason = ""

	var order []string
	for _, ln := range Lines(rep, Options{Width: 80, ASCII: true}) {
		for _, tag := range []string{"R1", "harga", "S1", "S2"} {
			if strings.Contains(ln, tag) {
				order = append(order, tag)
			}
		}
	}
	want := []string{"R1", "harga", "S1", "S2"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("urutan = %v, mau %v", order, want)
	}
}

func TestSRLadderShowsTouches(t *testing.T) {
	out := String(dummy(t), Options{Width: 100, ASCII: true})
	for _, want := range []string{"cluster 2,0%", "disentuh 2x", "disentuh 3x", "disentuh 4x"} {
		if !strings.Contains(out, want) {
			t.Errorf("output tidak memuat %q", want)
		}
	}
}

func TestChartRendered(t *testing.T) {
	out := String(dummy(t), Options{Width: 100})
	for _, want := range []string{"Chart · 90 candle", "● close", "ema20", "ema50"} {
		if !strings.Contains(out, want) {
			t.Errorf("chart tidak memuat %q", want)
		}
	}
}

func TestChartLegendColored(t *testing.T) {
	rep := dummy(t)
	lines := Options{Width: 100, Styles: DefaultStyles(true)}.chartLines(rep, 100)
	plain := ansi.Strip(strings.Join(lines, "\n"))
	// Tanpa melihat kode ANSI (profil warna tergantung terminal), teks
	// legenda setelah dilepas warnanya harus tetap utuh dan terbaca.
	for _, want := range []string{"● close", "· ema20", "+ ema50"} {
		if !strings.Contains(plain, want) {
			t.Errorf("legenda chart hilang setelah warna dilepas, tidak memuat %q:\n%s", want, plain)
		}
	}
	for _, ln := range lines {
		if got := ansi.StringWidth(ln); got > 100 {
			t.Errorf("baris chart melebihi lebar: %d kolom %q", got, ln)
		}
	}
}

func TestChartLegendASCII(t *testing.T) {
	out := String(dummy(t), Options{Width: 100, ASCII: true})
	for _, want := range []string{"* close", "o ema20", "+ ema50"} {
		if !strings.Contains(out, want) {
			t.Errorf("legenda ascii tidak memuat %q:\n%s", want, out)
		}
	}
}

func TestChartLegendHasDatesAndSeries(t *testing.T) {
	rep := dummy(t)
	lines := Options{Width: 100}.chartMetaLines(rep.Chart, 100)
	joined := strings.Join(lines, "\n")
	// Legenda tetap memuat rentang tanggal dan seri seperti semula;
	// yang dikurangi hanya duplikasi dengan footer TUI.
	if !strings.Contains(joined, "2026") {
		t.Errorf("legenda chart kehilangan rentang tanggal:\n%s", joined)
	}
	for _, want := range []string{"● close", "· ema20", "+ ema50"} {
		if !strings.Contains(joined, want) {
			t.Errorf("legenda chart tidak memuat %q:\n%s", want, joined)
		}
	}
}

func TestChartUsesBraille(t *testing.T) {
	out := String(dummy(t), Options{Width: 100})
	for _, r := range out {
		if r >= 0x2800 && r <= 0x28FF {
			return
		}
	}
	t.Error("grafik unicode harus memakai karakter braille")
}

func TestASCIIChartHasNoBraille(t *testing.T) {
	out := String(dummy(t), Options{Width: 100, ASCII: true})
	for _, r := range out {
		if r >= 0x2800 && r <= 0x28FF {
			t.Fatalf("mode --ascii bocor karakter braille %q", r)
		}
	}
}

func TestBrailleDots(t *testing.T) {
	cases := []struct {
		col, row int
		want     byte
	}{
		{0, 0, 0x01}, {0, 1, 0x02}, {0, 2, 0x04}, {0, 3, 0x40},
		{1, 0, 0x08}, {1, 1, 0x10}, {1, 2, 0x20}, {1, 3, 0x80},
	}
	for _, c := range cases {
		if got := brailleDots[c.row][c.col]; got != c.want {
			t.Errorf("brailleDots[%d][%d] = %#x, mau %#x", c.row, c.col, got, c.want)
		}
	}
}

func TestChartDegrades(t *testing.T) {
	rep := dummy(t)
	rep.Chart = nil
	rep.ChartReason = "butuh minimal 2 candle"
	out := String(rep, Options{Width: 80})
	if !strings.Contains(out, "Chart\nn/a (butuh minimal 2 candle)") {
		t.Errorf("chart n/a tidak tampil:\n%s", out)
	}
}

func TestMoneyQuoteUSDT(t *testing.T) {
	cases := map[float64]string{
		59_800.000015: "59.800",
		1_234.5:       "1.234,5",
		0.42:          "0,42",
		0.000012:      "0,000012",
		0.00000001:    "0,00000001",
	}
	for in, want := range cases {
		if got := MoneyQuote(in, market.QuoteUSDT); got != want {
			t.Errorf("MoneyQuote(%v, USDT) = %q, mau %q", in, got, want)
		}
	}
	// Presisi IDR tidak berubah oleh kehadiran cabang USDT.
	if got := MoneyQuote(0.000012, market.QuoteIDR); got != "0,000012" {
		t.Errorf("MoneyQuote IDR = %q", got)
	}
}

func TestUSDTReportUsesQuoteFormat(t *testing.T) {
	sym, err := market.Parse("BTC/USDT")
	if err != nil {
		t.Fatal(err)
	}
	rep := report.Dummy(sym, fixed)
	rep.Close = 0.42
	rep.SMA = []report.SMAValue{{Period: 20, Value: 0.000012, Available: true}}
	rep.EMA = &report.EMAState{Fast: 20, Slow: 50, FastValue: 0.42, SlowValue: 0.38, Trend: "Bullish"}
	rep.Chart = nil
	rep.ChartReason = "tes"
	rep.SR = &report.SRBlock{
		Weeks: 52, TolerancePct: 1,
		Levels: []report.SRLevel{
			{Price: 0.000012, Label: "S1", DistancePct: -1.2, Touches: 2},
			{Price: 0.5, Label: "R1", DistancePct: 1.2, Touches: 3},
		},
	}

	out := String(rep, Options{Width: 100})
	for _, want := range []string{"BTC/USDT", "0,42", "0,000012", "0,5"} {
		if !strings.Contains(out, want) {
			t.Errorf("output USDT tidak memuat %q:\n%s", want, out)
		}
	}
	for _, bad := range []string{" rb", " jt"} {
		if strings.Contains(out, bad) {
			t.Errorf("output USDT tidak boleh memakai satuan IDR %q:\n%s", bad, out)
		}
	}
}

func TestCompactMoney(t *testing.T) {
	cases := map[float64]string{
		1_257_013_735: "1,26 M",
		864_910_000:   "864,9 jt",
		1_512_000:     "1,5 jt",
		28_000:        "28 rb",
		950:           "950",
	}
	for in, want := range cases {
		if got := compactMoney(in); got != want {
			t.Errorf("compactMoney(%v) = %q, mau %q", in, got, want)
		}
	}
}

func TestCompactMoneyUSDT(t *testing.T) {
	cases := map[float64]string{
		59_800:        "59,8 K",
		2_500_000:     "2,5 M",
		1_200_000_000: "1,2 G",
		950:           "950",
		0.000012:      "0,000012",
	}
	for in, want := range cases {
		if got := compactMoneyQuote(in, market.QuoteUSDT); got != want {
			t.Errorf("compactMoneyQuote(%v, USDT) = %q, mau %q", in, got, want)
		}
	}
}

func TestCompactLabelIDX(t *testing.T) {
	sym, err := market.ParseFor(market.IDX, "BBCA")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[float64]string{
		5_900:     "5.900",
		48_250:    "48.250",
		1_250_000: "1,25 jt",
	}
	for in, want := range cases {
		if got := compactLabel(in, sym); got != want {
			t.Errorf("compactLabel(%v, IDX) = %q, mau %q", in, got, want)
		}
	}
}

func TestCSVExport(t *testing.T) {
	rep := dummy(t)
	out := CSV(rep)
	if !strings.Contains(out, "symbol,BTC/IDR") {
		t.Errorf("CSV harus memuat simbol: %s", out)
	}
	if !strings.Contains(out, "SMA") || !strings.Contains(out, "EMA") || !strings.Contains(out, "SR") {
		t.Errorf("CSV harus memuat SMA/EMA/SR: %s", out)
	}
	if !strings.Contains(out, "CHART") || !strings.Contains(out, "SEASONALITY") {
		t.Errorf("CSV harus memuat CHART/SEASONALITY: %s", out)
	}
}

// brailleMeanY menghitung rata-rata baris titik yang terisi pada satu sel
// braille (y kecil = titik di atas). Dipakai untuk memeriksa arah garis.
func brailleMeanY(r rune) float64 {
	mask := r - 0x2800
	bits := [][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	sum, n := 0, 0
	for y, pair := range bits {
		for _, bit := range pair {
			if mask&bit != 0 {
				sum += y
				n++
			}
		}
	}
	if n == 0 {
		return 0
	}
	return float64(sum) / float64(n)
}

func TestSparkline(t *testing.T) {
	up := Sparkline([]float64{1, 2, 3, 4, 5, 6, 7, 8}, 8, false)
	runes := []rune(up)
	if len(runes) != 8 {
		t.Fatalf("sparkline naik = %q, mau 8 kolom", up)
	}
	for _, r := range runes {
		if r < 0x2800 || r > 0x28FF {
			t.Errorf("sparkline unicode harus braille, dapat %q di %q", r, up)
		}
	}
	if brailleMeanY(runes[0]) <= brailleMeanY(runes[7]) {
		t.Errorf("sparkline naik harus mulai di bawah dan berakhir di atas: %q", up)
	}

	down := Sparkline([]float64{8, 7, 6, 5, 4, 3, 2, 1}, 8, false)
	dr := []rune(down)
	if len(dr) != 8 || brailleMeanY(dr[0]) >= brailleMeanY(dr[7]) {
		t.Errorf("sparkline turun harus mulai di atas dan berakhir di bawah: %q", down)
	}

	flat := Sparkline([]float64{5, 5, 5}, 3, false)
	if flat != "⠤⠤⠤" {
		t.Errorf("sparkline datar = %q, mau garis tengah braille", flat)
	}

	asc := Sparkline([]float64{1, 9, 3}, 6, true)
	if len([]rune(asc)) != 6 {
		t.Errorf("sparkline ASCII = %q, mau 6 kolom", asc)
	}
	for _, r := range asc {
		if r > 127 {
			t.Errorf("sparkline ASCII bocor non-ASCII %q di %q", r, asc)
		}
	}

	if got := Sparkline([]float64{1}, 6, false); got != "" {
		t.Errorf("sparkline 1 titik harus kosong, dapat %q", got)
	}
	if got := Sparkline([]float64{1, 2}, 0, false); got != "" {
		t.Errorf("sparkline lebar 0 harus kosong, dapat %q", got)
	}
}
