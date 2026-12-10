// Package technical menghitung blok indikator dari candle harian.
//
// Sumber kebenaran tetap chronos-calc/v2. Package ini hanya menjembatani hasil
// library ke model tampilan report, termasuk degradasi saat data kurang.
package technical

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/report"
)

// CrossFreshDays adalah berapa candle terakhir cross masih dianggap segar.
const CrossFreshDays = 5

// minSRWeeks adalah batas minimum library SupportResistance.
const minSRWeeks = 10

// srPivotWindow adalah jumlah minggu di kiri/kanan sebuah candle supaya
// dianggap swing. Library memakai 2, tapi karena kita sudah memberi candle
// mingguan, window 2 membuat dua minggu terakhir tidak pernah jadi pivot —
// justru di situ low terbaru sering berada. Window 1 tetap butuh konfirmasi
// satu minggu di kedua sisi.
const srPivotWindow = 1

// srMaxLevels adalah jumlah level per sisi yang ditampilkan (R1/R2, S1/S2).
const srMaxLevels = 2

// minSRTolerancePct adalah batas bawah toleransi S&R. 0,5% terlalu sempit
// untuk swing mingguan, jadi nilai di bawah 1% dinaikkan ke 1%.
const minSRTolerancePct = 1.0

// Params adalah parameter indikator dari profil aktif.
type Params struct {
	SMAPeriods            []int
	EMAFast               int
	EMASlow               int
	SRWeeks               int
	SRTolerancePct        float64 // jarak minimum level dari harga, persen
	SRClusterTolerancePct float64 // lebar penggabungan swing, persen
}

// Result adalah blok indikator siap dimasukkan ke report.Report.
// Reason berisi alasan blok tidak bisa dihitung (kosong kalau tersedia).
type Result struct {
	SMA    []report.SMAValue
	EMA    *report.EMAState
	Cross  *report.CrossState
	SR     *report.SRBlock
	Reason struct {
		SMA   string
		EMA   string
		Cross string
		SR    string
	}
}

// Analyze menghitung SMA per periode, tren EMA, cross harga vs EMA, dan S&R
// mingguan. smaPeriods diambil dari profil, jadi tidak memakai SMATrend yang
// hardcoded.
func Analyze(rows []chronoscalc.Candle, p Params) Result {
	var res Result
	norm := prepare(rows)
	closes := make([]float64, len(norm))
	for i, c := range norm {
		closes[i] = c.Close
	}

	res.SMA, res.Reason.SMA = smaBlock(closes, p.SMAPeriods)
	res.EMA, res.Reason.EMA = emaBlock(norm, p.EMAFast, p.EMASlow)
	res.Cross, res.Reason.Cross = crossBlock(norm, p.EMAFast)
	res.SR, res.Reason.SR = srBlock(norm, p.SRWeeks, p.SRTolerancePct, p.SRClusterTolerancePct)
	return res
}

// prepare menyalin, menyortir, dan membuang tanggal duplikat (yang terakhir
// menang) supaya pemotongan data untuk deteksi cross tetap kronologis.
func prepare(rows []chronoscalc.Candle) []chronoscalc.Candle {
	out := make([]chronoscalc.Candle, len(rows))
	copy(out, rows)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date < out[j].Date })

	dedup := out[:0]
	for i, c := range out {
		if i > 0 && c.Date == out[i-1].Date {
			dedup[len(dedup)-1] = c
			continue
		}
		dedup = append(dedup, c)
	}
	return dedup
}

func smaBlock(closes []float64, periods []int) ([]report.SMAValue, string) {
	if len(periods) == 0 {
		return nil, "profil tidak punya periode SMA"
	}
	out := make([]report.SMAValue, 0, len(periods))
	missing := 0
	for _, p := range periods {
		v := report.SMAValue{Period: p}
		got, err := chronoscalc.SMA(closes, p)
		if err != nil {
			missing++
			out = append(out, v)
			continue
		}
		v.Value, v.Available = got, true
		out = append(out, v)
	}
	if missing == len(periods) {
		return out, notEnough(maxInt(periods), len(closes))
	}
	return out, ""
}

func emaBlock(rows []chronoscalc.Candle, fast, slow int) (*report.EMAState, string) {
	res, err := chronoscalc.EMATrendWith(rows, fast, slow)
	if err != nil {
		return nil, describe(err)
	}
	if res.ShortEMA == nil || res.LongEMA == nil {
		return nil, "EMA belum tersedia"
	}
	trend := "Netral"
	switch res.Trend {
	case chronoscalc.TrendBullish:
		trend = "Bullish"
	case chronoscalc.TrendBearish:
		trend = "Bearish"
	}
	return &report.EMAState{
		Fast:      res.ShortPeriod,
		Slow:      res.LongPeriod,
		FastValue: *res.ShortEMA,
		SlowValue: *res.LongEMA,
		Trend:     trend,
	}, ""
}

func crossBlock(rows []chronoscalc.Candle, period int) (*report.CrossState, string) {
	if len(rows) < period+1 {
		return nil, notEnough(period+1, len(rows))
	}

	latest, err := chronoscalc.EMACrossWith(rows, period)
	if err != nil {
		return nil, describe(err)
	}
	side := ""
	if latest.EMA != nil {
		side = "atas"
		if latest.Close < *latest.EMA {
			side = "bawah"
		}
	}

	limit := CrossFreshDays
	if max := len(rows) - period; limit > max {
		limit = max
	}
	for k := 0; k < limit; k++ {
		res, err := chronoscalc.EMACrossWith(rows[:len(rows)-k], period)
		if err != nil {
			break
		}
		switch res.CrossType {
		case chronoscalc.CrossBullish:
			return &report.CrossState{Kind: "golden", BarsAgo: k, PriceSide: side}, ""
		case chronoscalc.CrossBearish:
			return &report.CrossState{Kind: "death", BarsAgo: k, PriceSide: side}, ""
		}
	}
	return nil, ""
}

func srBlock(rows []chronoscalc.Candle, weeks int, tolerancePct, clusterPct float64) (*report.SRBlock, string) {
	if weeks <= 0 {
		weeks = 52
	}
	if tolerancePct <= 0 {
		tolerancePct = 2.0
	}
	if tolerancePct < minSRTolerancePct {
		tolerancePct = minSRTolerancePct
	}
	if clusterPct <= 0 {
		clusterPct = tolerancePct
	}
	if clusterPct < minSRTolerancePct {
		clusterPct = minSRTolerancePct
	}

	weekly, err := chronoscalc.AggregateWeekly(rows)
	if err != nil {
		return nil, describe(err)
	}
	if len(weekly) < minSRWeeks {
		return nil, fmt.Sprintf("butuh minimal %d minggu (ada %d)", minSRWeeks, len(weekly))
	}

	// Pakai lookback profil dulu supaya level tetap dekat secara waktu.
	lookback := weeks
	if lookback > len(weekly) {
		lookback = len(weekly)
	}
	block, err := srLevels(weekly[len(weekly)-lookback:], tolerancePct, clusterPct)
	if err != nil {
		return nil, describe(err)
	}

	// Kalau salah satu sisi belum punya dua level, coba seluruh riwayat.
	// Ini yang membuat S1/S2 tetap muncul saat harga berada di low 52 minggu:
	// low terbaru belum tentu pivot, sedangkan low lama tetap valid sebagai
	// support. Lookback efektif dilaporkan di SRBlock.Weeks.
	if lookback < len(weekly) && !srComplete(block) {
		if full, ferr := srLevels(weekly, tolerancePct, clusterPct); ferr == nil && len(full.Levels) > len(block.Levels) {
			block = full
		}
	}
	return block, ""
}

// srLevels memetakan hasil library ke model report. Input harus sudah berupa
// candle mingguan; SupportResistance akan mengagregasinya lagi tanpa perubahan
// tanggal karena semuanya sudah hari Senin.
func srLevels(weekly []chronoscalc.Candle, tolerancePct, clusterPct float64) (*report.SRBlock, error) {
	res, err := chronoscalc.SupportResistance(weekly, chronoscalc.SROptions{
		TolerancePct:        tolerancePct / 100,
		ClusterTolerancePct: clusterPct / 100,
		Window:              srPivotWindow,
		MaxLevels:           srMaxLevels,
		MinWeeks:            minSRWeeks,
	})
	if err != nil {
		return nil, err
	}

	block := &report.SRBlock{
		Weeks:               res.WeeksCount,
		TolerancePct:        tolerancePct,
		ClusterTolerancePct: clusterPct,
		Levels:              make([]report.SRLevel, 0, len(res.Resistances)+len(res.Supports)),
	}
	add := func(levels []chronoscalc.SRLevel, prefix string) {
		for i, lv := range levels {
			dist := 0.0
			if res.CurrentPrice > 0 {
				dist = (lv.Price/res.CurrentPrice - 1) * 100
			}
			block.Levels = append(block.Levels, report.SRLevel{
				Price:       lv.Price,
				Label:       fmt.Sprintf("%s%d", prefix, i+1),
				DistancePct: math.Round(dist*100) / 100,
				Touches:     lv.Count,
			})
		}
	}
	add(res.Resistances, "R")
	add(res.Supports, "S")
	return block, nil
}

// srComplete true kalau kedua sisi sudah punya dua level.
func srComplete(block *report.SRBlock) bool {
	var r, s int
	for _, lv := range block.Levels {
		if strings.HasPrefix(lv.Label, "R") {
			r++
		} else {
			s++
		}
	}
	return r >= srMaxLevels && s >= srMaxLevels
}

func notEnough(need, have int) string {
	return fmt.Sprintf("butuh minimal %d candle (ada %d)", need, have)
}

func describe(err error) string {
	msg := strings.TrimPrefix(err.Error(), "chronos-calc: ")
	if errors.Is(err, chronoscalc.ErrNotEnoughData) {
		return msg
	}
	return "data belum bisa dihitung: " + msg
}

func maxInt(v []int) int {
	m := 0
	for _, n := range v {
		if n > m {
			m = n
		}
	}
	return m
}
