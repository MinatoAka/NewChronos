package report

import (
	"fmt"
	"time"
)

var bulan = [...]string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// FormatDate memformat tanggal sebagai "10 Des 2026".
func FormatDate(t time.Time) string {
	return fmt.Sprintf("%02d %s %d", t.Day(), bulan[t.Month()-1], t.Year())
}

// FormatDateTime menambahkan jam:menit.
func FormatDateTime(t time.Time) string {
	return fmt.Sprintf("%s %02d:%02d", FormatDate(t), t.Hour(), t.Minute())
}
