// Package cache menyimpan candle sementara di cache.json.
//
// Bukan database: satu file JSON, satu proses penulis, tulis atomik. Entri
// kedaluwarsa tetap dibaca untuk mode stale saat semua sumber gagal.
package cache

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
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

// MarshalJSON menulis array 6 elemen. Ditulis manual dengan strconv
// supaya tidak ada boxing [6]any per candle: cache berisi ribuan
// candle dan Put menulis ulang seluruh file setiap kali.
func (c Candle) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, 64)
	b = append(b, '[')
	b = appendJSONString(b, c.Date)
	for _, v := range [5]float64{c.Open, c.High, c.Low, c.Close, c.Volume} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("json: nilai candle tidak terhingga: %v", v)
		}
		b = append(b, ',')
		b = appendJSONFloat(b, v)
	}
	return append(b, ']'), nil
}

// UnmarshalJSON menerima array 6 elemen; angka boleh berupa string (sebagian
// sumber mengirim volume sebagai string). Parse manual tanpa refleksi:
// Open membaca cache ribuan candle setiap startup.
func (c *Candle) UnmarshalJSON(b []byte) error {
	elems, err := splitJSONArray(b)
	if err != nil {
		return err
	}
	if len(elems) != 6 {
		return fmt.Errorf("candle harus 6 elemen, dapat %d", len(elems))
	}
	date, err := decodeJSONString(elems[0])
	if err != nil {
		return fmt.Errorf("tanggal: %w", err)
	}
	c.Date = date
	dst := [5]*float64{&c.Open, &c.High, &c.Low, &c.Close, &c.Volume}
	for i, p := range dst {
		v, err := decodeJSONFloat(elems[i+1])
		if err != nil {
			return fmt.Errorf("elemen %d: %w", i+1, err)
		}
		*p = v
	}
	return nil
}

func appendJSONString(b []byte, s string) []byte {
	needsEscape := false
	for i := 0; i < len(s); i++ {
		if s[i] == '"' || s[i] == '\\' || s[i] < 0x20 {
			needsEscape = true
			break
		}
	}
	if needsEscape {
		q, _ := json.Marshal(s)
		return append(b, q...)
	}
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"')
}

// appendJSONFloat meniru pilihan format encoding/json ('f' pada rentang
// wajar, 'e' di luar itu) supaya angka cache tetap terbaca manusia.
func appendJSONFloat(b []byte, f float64) []byte {
	abs := math.Abs(f)
	if abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		return strconv.AppendFloat(b, f, 'e', -1, 64)
	}
	return strconv.AppendFloat(b, f, 'f', -1, 64)
}

// splitJSONArray memecah badan array JSON menjadi elemen mentah
// (sub-slice dari b): string dilewati termasuk escape-nya, elemen lain
// berhenti di koma atau kurung tutup. Cukup untuk array candle berisi
// 6 skalar dan jauh lebih murah daripada Unmarshal per elemen.
func splitJSONArray(b []byte) ([][]byte, error) {
	i := 0
	skipWS := func() {
		for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r') {
			i++
		}
	}
	skipWS()
	if i >= len(b) || b[i] != '[' {
		return nil, errors.New("candle harus berupa array")
	}
	i++
	var elems [][]byte
	skipWS()
	if i < len(b) && b[i] == ']' {
		return elems, nil
	}
	for {
		skipWS()
		if i >= len(b) {
			return nil, errors.New("array candle tidak lengkap")
		}
		start := i
		if b[i] == '"' {
			i++
			for i < len(b) {
				if b[i] == '\\' {
					i += 2
					continue
				}
				if b[i] == '"' {
					i++
					break
				}
				i++
			}
		} else {
			for i < len(b) && b[i] != ',' && b[i] != ']' {
				i++
			}
		}
		elems = append(elems, bytes.TrimSpace(b[start:i]))
		skipWS()
		if i >= len(b) {
			return nil, errors.New("array candle tidak lengkap")
		}
		if b[i] == ',' {
			i++
			continue
		}
		if b[i] == ']' {
			break
		}
		return nil, fmt.Errorf("karakter tak terduga %q pada array candle", b[i])
	}
	return elems, nil
}

func decodeJSONString(raw []byte) (string, error) {
	raw = bytes.TrimSpace(raw)
	if string(raw) == "null" {
		return "", nil
	}
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", fmt.Errorf("bukan string: %s", string(raw))
	}
	if bytes.IndexByte(raw, '\\') >= 0 {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", err
		}
		return s, nil
	}
	return string(raw[1 : len(raw)-1]), nil
}

func decodeJSONFloat(raw []byte) (float64, error) {
	raw = bytes.TrimSpace(raw)
	if string(raw) == "null" {
		return 0, nil
	}
	if len(raw) > 0 && raw[0] == '"' {
		s, err := decodeJSONString(raw)
		if err != nil {
			return 0, errors.New("bukan angka")
		}
		return strconv.ParseFloat(s, 64)
	}
	v, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return 0, errors.New("bukan angka")
	}
	return v, nil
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

// saveDelay adalah jeda debounce PutPrunedDeferred: banyak load paralel
// (mis. semua tab TUI saat startup) digabung menjadi satu kali tulis.
// Cache bersifat disposable, jadi jeda ini aman; Flush memaksa simpan
// saat sesi berakhir.
const saveDelay = 500 * time.Millisecond

// Store adalah cache dalam memori yang dicerminkan ke satu file JSON.
// Semua metode aman dipakai dari beberapa goroutine.
type Store struct {
	path     string
	mu       sync.Mutex
	entries  map[string]*Entry
	refs     map[string]json.RawMessage
	warnings []string
	dirty    bool
	timer    *time.Timer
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
	s.stopTimerLocked()
	if err := s.saveLocked(); err != nil {
		s.dirty = true
		return err
	}
	s.dirty = false
	return nil
}

// PutPruned membuang entri kedaluwarsa lalu menyimpan entri baru dengan
// SATU kali tulis file — jalur loader sebelumnya memanggil Prune lalu
// Put, dan file bisa tertulis dua kali hanya untuk satu fetch.
func (s *Store) PutPruned(key string, e *Entry, maxAge time.Duration, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.pruneLocked(maxAge, now)
	s.entries[key] = e
	s.stopTimerLocked()
	if err := s.saveLocked(); err != nil {
		s.dirty = true
		return n, err
	}
	s.dirty = false
	return n, nil
}

// PutPrunedDeferred sama seperti PutPruned tetapi penulisan file
// ditunda (debounce saveDelay) dan digabung dengan perubahan
// berikutnya. Dipakai sesi TUI yang memuat banyak tab paralel.
// Perubahan hanya di memori sampai timer atau Flush menulisnya;
// entri yang baru saja di-prune di memori ikut hilang dari disk
// hanya setelah simpan berhasil.
func (s *Store) PutPrunedDeferred(key string, e *Entry, maxAge time.Duration, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.pruneLocked(maxAge, now)
	s.entries[key] = e
	s.scheduleSaveLocked()
	return n, nil
}

// Flush menulis perubahan tertunda (dari PutPrunedDeferred) sekarang.
// Aman dipanggil beberapa kali dan saat tidak ada perubahan.
func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopTimerLocked()
	if !s.dirty {
		return nil
	}
	if err := s.saveLocked(); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

// Prune membuang entri yang lebih tua dari maxAge dan menulis file bila ada
// yang terhapus.
func (s *Store) Prune(maxAge time.Duration, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.pruneLocked(maxAge, now)
	if n == 0 {
		return 0, nil
	}
	s.stopTimerLocked()
	if err := s.saveLocked(); err != nil {
		s.dirty = true
		return n, err
	}
	s.dirty = false
	return n, nil
}

func (s *Store) pruneLocked(maxAge time.Duration, now time.Time) int {
	n := 0
	for k, e := range s.entries {
		if e == nil || now.Sub(e.FetchedAt) > maxAge {
			delete(s.entries, k)
			n++
		}
	}
	return n
}

func (s *Store) stopTimerLocked() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

func (s *Store) scheduleSaveLocked() {
	s.dirty = true
	s.stopTimerLocked()
	s.timer = time.AfterFunc(saveDelay, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.timer = nil
		if !s.dirty {
			return
		}
		if err := s.saveLocked(); err != nil {
			// dirty tetap true agar Flush berikutnya mencoba lagi.
			s.warnings = append(s.warnings, fmt.Sprintf("simpan cache %s gagal: %v", s.path, err))
			return
		}
		s.dirty = false
	})
}

func (s *Store) saveLocked() error {
	f := diskFile{Version: Version, Entries: s.entries, Refs: s.refs}
	// Tanpa indent: file cache dibaca mesin setiap startup, dan
	// indentasi ribuan candle hanya membesarkan file serta waktu
	// marshal/parse. Format lama tetap terbaca (JSON ignoran spasi).
	b, err := json.Marshal(f)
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
