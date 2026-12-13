// Package cache menyimpan candle sementara di cache.json.
//
// Bukan database: satu file JSON, satu proses penulis, tulis atomik. Entri
// kedaluwarsa tetap dibaca untuk mode stale saat semua sumber gagal.
package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// Version adalah versi format cache.json.
const Version = 1

// Candle disimpan sebagai array [date, open, high, low, close, volume] supaya
// file tetap kecil. Date berformat YYYY-MM-DD (UTC).
type Candle struct {
	Date   string
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume float64
}

// MarshalJSON menulis array 6 elemen.
func (c Candle) MarshalJSON() ([]byte, error) {
	return json.Marshal([6]any{c.Date, c.Open, c.High, c.Low, c.Close, c.Volume})
}

// UnmarshalJSON menerima array 6 elemen; angka boleh berupa string (sebagian
// sumber mengirim volume sebagai string).
func (c *Candle) UnmarshalJSON(b []byte) error {
	var arr []json.RawMessage
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	if len(arr) != 6 {
		return fmt.Errorf("candle harus 6 elemen, dapat %d", len(arr))
	}
	if err := json.Unmarshal(arr[0], &c.Date); err != nil {
		return fmt.Errorf("tanggal: %w", err)
	}
	dst := []*float64{&c.Open, &c.High, &c.Low, &c.Close, &c.Volume}
	for i, p := range dst {
		v, err := decodeFloat(arr[i+1])
		if err != nil {
			return fmt.Errorf("elemen %d: %w", i+1, err)
		}
		*p = v
	}
	return nil
}

func decodeFloat(raw json.RawMessage) (float64, error) {
	var f float64
	if err := json.Unmarshal(raw, &f); err == nil {
		return f, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, errors.New("bukan angka")
	}
	return strconv.ParseFloat(s, 64)
}

// Entry adalah satu simbol pada satu resolusi.
type Entry struct {
	Source string `json:"source"`
	Symbol string `json:"symbol"`
	Market string `json:"market"`
	// Name adalah nama resmi simbol dari sumber (khusus saham);
	// entri cache lama tidak punya field ini dan tetap terbaca.
	Name      string    `json:"name,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
	LastDate  string    `json:"last_date"`
	Adjusted  bool      `json:"adjusted"`
	Candles   []Candle  `json:"candles"`
}

type diskFile struct {
	Version int                        `json:"version"`
	Entries map[string]*Entry          `json:"entries"`
	Refs    map[string]json.RawMessage `json:"refs,omitempty"`
}

// Store adalah cache dalam memori yang dicerminkan ke satu file JSON.
// Semua metode aman dipakai dari beberapa goroutine.
type Store struct {
	path     string
	mu       sync.Mutex
	entries  map[string]*Entry
	refs     map[string]json.RawMessage
	warnings []string
}

// Open membaca cache. File yang tidak ada dianggap kosong; file rusak
// diabaikan dengan peringatan, bukan error.
func Open(path string) (*Store, error) {
	s := &Store{path: path, entries: map[string]*Entry{}, refs: map[string]json.RawMessage{}}
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return s, nil
		}
		return nil, fmt.Errorf("baca cache %s: %w", path, err)
	}

	var f diskFile
	if err := json.Unmarshal(b, &f); err != nil {
		s.warnings = append(s.warnings, fmt.Sprintf("cache %s rusak (%v), diabaikan", path, err))
		return s, nil
	}
	if f.Entries != nil {
		s.entries = f.Entries
	}
	if f.Refs != nil {
		s.refs = f.Refs
	}
	return s, nil
}

// Path mengembalikan lokasi file cache.
func (s *Store) Path() string { return s.path }

// Warnings berisi masalah non-fatal saat membuka cache.
func (s *Store) Warnings() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.warnings...)
}

// Len adalah jumlah entri di memori.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}

// Get mengembalikan entri tanpa memedulikan TTL.
func (s *Store) Get(key string) (*Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[key]
	return e, ok
}

// Fresh melaporkan apakah entri masih dalam TTL.
func Fresh(e *Entry, ttl time.Duration, now time.Time) bool {
	if e == nil || ttl <= 0 {
		return false
	}
	age := now.Sub(e.FetchedAt)
	return age <= ttl
}

// Put menyimpan entri lalu menulis file secara atomik.
func (s *Store) Put(key string, e *Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = e
	return s.saveLocked()
}

// Prune membuang entri yang lebih tua dari maxAge dan menulis file bila ada
// yang terhapus.
func (s *Store) Prune(maxAge time.Duration, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k, e := range s.entries {
		if e == nil || now.Sub(e.FetchedAt) > maxAge {
			delete(s.entries, k)
			n++
		}
	}
	if n == 0 {
		return 0, nil
	}
	return n, s.saveLocked()
}

func (s *Store) saveLocked() error {
	f := diskFile{Version: Version, Entries: s.entries, Refs: s.refs}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("encode cache: %w", err)
	}
	if err := writeAtomic(s.path, append(b, '\n')); err != nil {
		return err
	}
	return nil
}

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("buat direktori cache: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".cache-*.tmp")
	if err != nil {
		return fmt.Errorf("tulis cache: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("tulis cache: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod cache: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync cache: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("tutup cache: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("rename cache: %w", err)
	}
	return nil
}
