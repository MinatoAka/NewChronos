package cache

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
)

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
			closed := false
			for i < len(b) {
				if b[i] == '\\' {
					if i+1 >= len(b) {
						return nil, errors.New("array candle tidak lengkap")
					}
					i += 2
					continue
				}
				if b[i] == '"' {
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, errors.New("array candle tidak lengkap")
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
			i++
			skipWS()
			if i != len(b) {
				return nil, errors.New("data berlebih setelah array candle")
			}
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
