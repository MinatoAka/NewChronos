package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveCreatesCleanConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	cfg := &Config{Theme: "nord"}
	if err := cfg.Save(p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "null") {
		t.Fatalf("file baru tidak boleh berisi null:\n%s", b)
	}
	if !strings.Contains(string(b), `"theme": "nord"`) {
		t.Fatalf("theme hilang:\n%s", b)
	}
	// file harus tetap bisa di-load sebagai config valid (default + tema)
	loaded, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Theme != "nord" {
		t.Fatalf("tema tidak terbaca: %q", loaded.Theme)
	}
}
