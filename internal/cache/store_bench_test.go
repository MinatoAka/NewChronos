package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var benchSizes = []struct {
	name    string
	entries int
	candles int
}{
	{"1x400", 1, 400},
	{"8x800", 8, 800},
	{"16x1400", 16, 1400},
}

func benchEntry(id, candles int, at time.Time) *Entry {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := make([]Candle, candles)
	for i := range rows {
		price := 100 + float64((i+id)%50)
		rows[i] = Candle{
			Date:   start.AddDate(0, 0, i).Format("2006-01-02"),
			Open:   price,
			High:   price + 1,
			Low:    price - 1,
			Close:  price + 0.5,
			Volume: 1000 + float64(i),
		}
	}
	return &Entry{
		Source:    "bench",
		Symbol:    fmt.Sprintf("SYM%d", id),
		Market:    "crypto",
		FetchedAt: at,
		LastDate:  rows[len(rows)-1].Date,
		Candles:   rows,
	}
}

func writeBenchCache(b *testing.B, entries, candles int) (string, *Entry) {
	b.Helper()
	path := filepath.Join(b.TempDir(), "cache.json")
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	data := diskFile{Version: Version, Entries: make(map[string]*Entry, entries)}
	var sample *Entry
	for i := 0; i < entries; i++ {
		e := benchEntry(i, candles, now)
		data.Entries[fmt.Sprintf("bench:%d:1d", i)] = e
		if i == 0 {
			sample = e
		}
	}
	raw, err := json.Marshal(data)
	if err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		b.Fatal(err)
	}
	return path, sample
}

func BenchmarkOpen(b *testing.B) {
	for _, sz := range benchSizes {
		b.Run(sz.name, func(b *testing.B) {
			path, _ := writeBenchCache(b, sz.entries, sz.candles)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s, err := Open(path)
				if err != nil {
					b.Fatal(err)
				}
				if s.Len() != sz.entries {
					b.Fatalf("entri = %d, mau %d", s.Len(), sz.entries)
				}
			}
		})
	}
}

func BenchmarkPut(b *testing.B) {
	for _, sz := range benchSizes {
		b.Run(sz.name, func(b *testing.B) {
			path, sample := writeBenchCache(b, sz.entries, sz.candles)
			s, err := Open(path)
			if err != nil {
				b.Fatal(err)
			}
			base := sample.FetchedAt
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := *sample
				e.FetchedAt = base.Add(time.Duration(i+1) * time.Second)
				if err := s.Put("bench:update", &e); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPutUnchanged(b *testing.B) {
	for _, sz := range benchSizes {
		b.Run(sz.name, func(b *testing.B) {
			path, sample := writeBenchCache(b, sz.entries, sz.candles)
			s, err := Open(path)
			if err != nil {
				b.Fatal(err)
			}
			if err := s.Put("bench:update", sample); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := *sample
				if err := s.Put("bench:update", &e); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
