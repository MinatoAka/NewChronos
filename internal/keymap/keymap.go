// Package keymap menyimpan aksi TUI yang bisa di-override dari config.json.
// Nilai override memakai nama tombol Bubble Tea, mis. "ctrl+x" atau "shift+tab".
package keymap

import (
	"fmt"
	"sort"
	"strings"
)

// Action adalah nama aksi yang boleh di-override. Daftar ini juga dipakai
// validasi config, jadi tetap kecil dan stabil.
var actionOrder = []string{
	"leader", "palette", "help", "quit",
	"next_tab", "prev_tab",
	"profile_crypto", "profile_stock", "profile_us", "profile",
	"open", "close", "sidebar", "refresh", "cache", "export",
	"focus_left", "focus_right",
}

// Map memetakan aksi ke satu atau beberapa tombol. Tombol pertama adalah
// binding utama yang ditampilkan di bantuan.
type Map map[string][]string

// Actions mengembalikan nama aksi yang valid, terurut.
func Actions() []string {
	return append([]string(nil), actionOrder...)
}

// Default mengembalikan binding bawaan. Beberapa aksi punya alias supaya
// tetap nyaman di keyboard HP.
func Default() Map {
	return Map{
		"leader":         {"ctrl+x"},
		"palette":        {"ctrl+p"},
		"help":           {"?"},
		"quit":           {"ctrl+c"},
		"next_tab":       {"tab", "ctrl+tab", "]"},
		"prev_tab":       {"shift+tab", "ctrl+shift+tab", "["},
		"profile_crypto": {"1"},
		"profile_stock":  {"2"},
		"profile_us":     {"3"},
		"profile":        {"p"},
		"open":           {"n"},
		"close":          {"w"},
		"sidebar":        {"b"},
		"refresh":        {"r"},
		"cache":          {"c"},
		"export":         {"e"},
		"focus_left":     {"left"},
		"focus_right":    {"right"},
	}
}

// New menyalin default lalu mengganti binding untuk aksi yang di-override.
// Override mengganti seluruh alias aksi tersebut dengan satu tombol baru.
func New(overrides map[string]string) (Map, error) {
	m := Default()
	known := make(map[string]bool, len(actionOrder))
	for _, a := range actionOrder {
		known[a] = true
	}
	names := make([]string, 0, len(overrides))
	for action := range overrides {
		names = append(names, action)
	}
	sort.Strings(names)
	for _, action := range names {
		if !known[action] {
			return nil, fmt.Errorf("keys: aksi %q tidak dikenal (pilihan: %s)", action, strings.Join(actionOrder, ", "))
		}
		key := strings.TrimSpace(overrides[action])
		if key == "" {
			return nil, fmt.Errorf("keys: aksi %q tidak boleh kosong", action)
		}
		m[action] = []string{key}
	}
	return m, nil
}

// Has true kalau key terdaftar untuk aksi.
func (m Map) Has(action, key string) bool {
	for _, k := range m[action] {
		if k == key {
			return true
		}
	}
	return false
}

// Primary mengembalikan binding utama untuk ditampilkan di bantuan.
func (m Map) Primary(action string) string {
	if keys := m[action]; len(keys) > 0 {
		return keys[0]
	}
	return ""
}
