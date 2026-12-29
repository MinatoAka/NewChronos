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

func TestPutPrunedDeferredFlushAndPrune(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	oldKey, newKey := "old:1d", "new:1d"
	if err := s.Put(oldKey, entry(now.Add(-8*24*time.Hour))); err != nil {
		t.Fatal(err)
	}

	n, err := s.PutPrunedDeferred(newKey, entry(now), 7*24*time.Hour, now)
	if err != nil || n != 1 {
		t.Fatalf("deferred prune = %d, %v", n, err)
	}
	if _, ok := s.Get(oldKey); ok {
		t.Error("entri lama harus terhapus dari memori")
	}
	if _, ok := s.Get(newKey); !ok {
		t.Error("entri baru harus ada di memori")
	}

	// Belum boleh ada perubahan di disk sebelum timer atau Flush.
	disk, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := disk.Get(oldKey); !ok {
		t.Error("prune deferred tidak boleh menulis disk sebelum Flush")
	}
	if _, ok := disk.Get(newKey); ok {
		t.Error("entri baru tidak boleh ada di disk sebelum Flush")
	}

	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	disk, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := disk.Get(oldKey); ok {
		t.Error("entri lama harus hilang dari disk setelah Flush")
	}
	if _, ok := disk.Get(newKey); !ok {
		t.Error("entri baru harus tersimpan setelah Flush")
	}
	if err := s.Flush(); err != nil {
		t.Fatalf("Flush kedua harus no-op: %v", err)
	}
}

func TestDeferredAutoSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Flush()
	s.saveDelay = 10 * time.Millisecond
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	key := "indodax:BTCIDR:1d"
	if _, err := s.PutPrunedDeferred(key, entry(now), 7*24*time.Hour, now); err != nil {
		t.Fatal(err)
	}
	if disk, err := Open(path); err != nil {
		t.Fatal(err)
	} else if _, ok := disk.Get(key); ok {
		t.Fatal("deferred tidak boleh langsung menulis disk")
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		disk, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := disk.Get(key); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timer deferred tidak menyimpan cache")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestUnchangedPutDoesNotRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	key := "indodax:BTCIDR:1d"
	if err := s.Put(key, entry(now)); err != nil {
		t.Fatal(err)
	}
	fixed := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}

	if err := s.Put(key, entry(now)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutPruned(key, entry(now), 7*24*time.Hour, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutPrunedDeferred(key, entry(now), 7*24*time.Hour, now); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	dirty, timer := s.dirty, s.timer
	s.mu.Unlock()
	if dirty || timer != nil {
		t.Error("entri identik tidak boleh menjadwalkan simpan")
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.ModTime().Equal(fixed) {
		t.Errorf("file ditulis ulang tanpa perubahan: mtime %v", fi.ModTime())
	}
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	fi, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.ModTime().Equal(fixed) {
		t.Error("Flush tanpa perubahan tidak boleh menulis file")
	}
}

func TestSaveFailureKeepsDirtyAndRetries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(path, "marker")
	if err := os.WriteFile(marker, []byte("lama"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	key := "indodax:BTCIDR:1d"
	if err := s.Put(key, entry(now)); err == nil {
		t.Fatal("Put harus gagal saat target berupa direktori")
	}
	if _, ok := s.Get(key); !ok {
		t.Error("entri harus tetap ada di memori setelah gagal simpan")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("isi target lama harus utuh: %v", err)
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, ".cache-*.tmp")); len(matches) != 0 {
		t.Errorf("file sementara tertinggal: %v", matches)
	}
	if err := s.Flush(); err == nil {
		t.Fatal("Flush harus tetap gagal selama target tidak bisa ditulis")
	}
	if !s.dirty {
		t.Error("dirty harus tetap true agar Flush berikutnya mencoba lagi")
	}

	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := s.Flush(); err != nil {
		t.Fatalf("retry Flush harus berhasil: %v", err)
	}
	disk, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := disk.Get(key); !ok {
		t.Error("entri hilang setelah retry berhasil")
	}
}

func TestCandleUnmarshalBoundaries(t *testing.T) {
	valid := []struct {
		name string
		raw  string
		want string
		vol  float64
	}{
		{"angka", `["2026-12-09",1,2,0.5,1.5,10]`, "2026-12-09", 10},
		{"spasi_dan_string", ` [ "2026-12-09" , 1, 2, 0.5, 1.5, "12.75" ] `, "2026-12-09", 12.75},
		{"escape", `["2026-\u0031\u0032-09",1,2,0.5,1.5,"1e2"]`, "2026-12-09", 100},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			var c Candle
			if err := c.UnmarshalJSON([]byte(tc.raw)); err != nil {
				t.Fatal(err)
			}
			if c.Date != tc.want || c.Volume != tc.vol {
				t.Errorf("candle = %+v", c)
			}
		})
	}

	invalid := []struct {
		name string
		raw  string
	}{
		{"bukan_array", `{"date":"2026-12-09"}`},
		{"kurang_elemen", `["2026-12-09",1,2,3,4]`},
		{"lebih_elemen", `["2026-12-09",1,2,3,4,5,6]`},
		{"array_terbuka", `["2026-12-09",1,2,3,4,5`},
		{"string_terbuka", `["2026-12-09`},
		{"escape_terpotong", "[\"2026-12-09\\"},
		{"tanggal_bukan_string", `[1,1,2,3,4,5]`},
		{"angka_rusak", `["2026-12-09",1,2,3,4,abc]`},
		{"volume_rusak", `["2026-12-09",1,2,3,4,"abc"]`},
		{"sampah_setelah_array", `["2026-12-09",1,2,3,4,5]]`},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			var c Candle
			if err := c.UnmarshalJSON([]byte(tc.raw)); err == nil {
				t.Fatalf("input rusak diterima: %+v", c)
			}
		})
	}
}

func TestOpenCorruptCandleIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	raw := `{"version":1,"entries":{"x":{"source":"x","candles":[["2026-12-09",1,2,3,4]]}}}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("cache dengan candle rusak tidak boleh error: %v", err)
	}
	if s.Len() != 0 {
		t.Error("cache dengan candle rusak harus diabaikan")
	}
	if len(s.Warnings()) == 0 {
		t.Error("harus ada peringatan")
	}
}
