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

func TestSparkline(t *testing.T) {
	up := Sparkline([]float64{1, 2, 3, 4, 5, 6, 7, 8}, 8, false)
	if len([]rune(up)) != 8 {
		t.Errorf("sparkline naik = %q, mau 8 kolom", up)
	}
	if []rune(up)[0] >= []rune(up)[7] {
		t.Errorf("sparkline naik harus mengecil ke membesar: %q", up)
	}
	flat := Sparkline([]float64{5, 5, 5}, 3, false)
	if flat != "▅▅▅" {
		t.Errorf("sparkline datar = %q, mau tengah", flat)
	}
	asc := Sparkline([]float64{1, 9, 3}, 6, true)
	for _, r := range asc {
		if r > 127 {
			t.Errorf("sparkline ASCII bocor non-ASCII %q di %q", r, asc)
		}
	}
	if got := Sparkline([]float64{1}, 6, false); got != "" {
		t.Errorf("sparkline 1 titik harus kosong, dapat %q", got)
	}
}
