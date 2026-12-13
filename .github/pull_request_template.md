## Ringkasan perubahan

<!-- Jelaskan apa yang berubah dan kenapa, dalam Bahasa Indonesia santai seperti commit di repo ini. -->

## Jenis perubahan

- [ ] Perbaikan bug
- [ ] Fitur baru
- [ ] Dokumentasi
- [ ] Refactor / pemeliharaan

<!-- Tautkan issue terkait bila ada: "Memperbaiki #123" -->

## Checklist

- [ ] `gofmt -l .` bersih (output kosong)
- [ ] `go vet ./...` bersih
- [ ] `go test -count=1 ./...` lulus, termasuk tes regresi untuk perbaikan bug
- [ ] Tes berjalan offline (`httptest`/file sementara) — tidak ada panggilan jaringan nyata atau kredensial asli di tes
- [ ] Dokumentasi diperbarui bila perilaku pengguna berubah ([README](https://github.com/MinatoAka/NewChronos/blob/main/README.md) / `docs/`)
- [ ] Tidak ada `config.json`, `cache.json`, binary, atau rahasia yang ikut ter-commit
- [ ] Perubahan kecil dan fokus pada satu tujuan

## Catatan tambahan

<!-- Hal-hal yang perlu diperhatikan reviewer: keputusan desain, keterbatasan, langkah verifikasi manual, dsb. -->

Saya telah membaca dan menyetujui [Kode Etik Komunitas](https://github.com/MinatoAka/NewChronos/blob/main/CODE_OF_CONDUCT.md) serta [Panduan Kontribusi](https://github.com/MinatoAka/NewChronos/blob/main/CONTRIBUTING.md).
