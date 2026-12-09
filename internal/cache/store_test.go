package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func entry(at time.Time) *Entry {
	return &Entry{
		Source: "indodax", Symbol: "BTCIDR", Market: "crypto",
		FetchedAt: at, LastDate: "2026-12-09",
		Candles: []Candle{{Date: "2026-12-09", Open: 1, High: 2, Low: 0.5, Close: 1.5, Volume: 10}},
	}
}

func TestPutGetPrune(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	if err := s.Put("indodax:BTCIDR:1d", entry(now)); err != nil {
		t.Fatal(err)
	}

	// Buka ulang untuk memastikan benar-benar tersimpan di disk.
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := s2.Get("indodax:BTCIDR:1d")
	if !ok {
		t.Fatal("entri hilang setelah dibuka ulang")
	}
	if len(e.Candles) != 1 || e.Candles[0].Close != 1.5 || e.Candles[0].Date != "2026-12-09" {
		t.Errorf("candle tidak bulat sempurna: %+v", e.Candles)
	}

	if !Fresh(e, 5*time.Minute, now.Add(4*time.Minute)) {
		t.Error("4 menit harus masih segar untuk TTL 5 menit")
	}
	if Fresh(e, 5*time.Minute, now.Add(6*time.Minute)) {
		t.Error("6 menit harus kedaluwarsa")
	}

	n, err := s2.Prune(7*24*time.Hour, now.Add(8*24*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("prune = %d, %v", n, err)
	}
	if s2.Len() != 0 {
		t.Error("entri lama harus terhapus")
	}
}

func TestCorruptFileIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := os.WriteFile(path, []byte("{bukan json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("file rusak tidak boleh error: %v", err)
	}
	if s.Len() != 0 {
		t.Error("cache rusak harus dianggap kosong")
	}
	if len(s.Warnings()) == 0 {
		t.Error("harus ada peringatan")
	}
}

func TestStringVolumeDecode(t *testing.T) {
	var e Entry
	raw := `{"source":"x","candles":[["2026-12-09",1,2,0.5,1.5,"12.75"]]}`
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if e.Candles[0].Volume != 12.75 {
		t.Errorf("volume = %v", e.Candles[0].Volume)
	}
}
