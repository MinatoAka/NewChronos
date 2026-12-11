package keymap

import "testing"

func TestDefaultHasAllActions(t *testing.T) {
	m := Default()
	for _, a := range Actions() {
		if len(m[a]) == 0 || m.Primary(a) == "" {
			t.Errorf("aksi %q tidak punya binding", a)
		}
	}
	if !m.Has("next_tab", "tab") || !m.Has("next_tab", "]") {
		t.Errorf("alias next_tab hilang: %v", m["next_tab"])
	}
}

func TestNewOverrideReplacesAliases(t *testing.T) {
	m, err := New(map[string]string{"leader": "ctrl+a", "next_tab": "l"})
	if err != nil {
		t.Fatal(err)
	}
	if !m.Has("leader", "ctrl+a") || m.Has("leader", "ctrl+x") {
		t.Errorf("leader tidak ter-override: %v", m["leader"])
	}
	if !m.Has("next_tab", "l") || m.Has("next_tab", "tab") {
		t.Errorf("next_tab harus hanya l: %v", m["next_tab"])
	}
	if m.Primary("quit") != "ctrl+c" {
		t.Errorf("aksi lain berubah: %q", m.Primary("quit"))
	}
}

func TestNewRejectsInvalid(t *testing.T) {
	if _, err := New(map[string]string{"tidak_ada": "x"}); err == nil {
		t.Error("aksi tidak dikenal harus ditolak")
	}
	if _, err := New(map[string]string{"leader": "  "}); err == nil {
		t.Error("binding kosong harus ditolak")
	}
}
