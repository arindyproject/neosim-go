package dto

import "strings"

// DuplicateCriteria nilai yang akan dicek. String kosong = tidak dicek.
type DuplicateCriteria struct {
	Code     string
	Barcode  string
	Name     string
	KFCode   string
	BPJSCode string
	FHIRCode string
}

type DuplicateMatch struct {
	Field    string  `json:"field"`
	Value    string  `json:"value"`
	Blocking bool    `json:"blocking"` // true = tidak boleh disimpan
	ID       int64   `json:"id"`
	Code     *string `json:"code"`
	Name     string  `json:"name"`
	IsAktif  bool    `json:"is_aktif"`
}

// DuplicateObatError dikembalikan service, ditangkap handler menjadi HTTP 409.
type DuplicateObatError struct {
	Matches []DuplicateMatch
}

func (e *DuplicateObatError) Error() string {
	if len(e.Matches) == 0 {
		return "Data obat sudah ada"
	}
	fields := make([]string, 0, len(e.Matches))
	for _, m := range e.Matches {
		fields = append(fields, m.Field+" '"+m.Value+"' (dipakai "+m.Name+")")
	}
	return "Data obat sudah ada: " + strings.Join(fields, ", ")
}
