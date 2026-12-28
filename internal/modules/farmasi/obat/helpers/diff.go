// Package helpers berisi helper internal modul obat.
package helpers

import (
	"bytes"
	"encoding/json"
	"reflect"
)

// FieldChange menyimpan nilai sebelum dan sesudah sebuah field.
type FieldChange struct {
	Old any `json:"old"`
	New any `json:"new"`
}

// Changes adalah kumpulan perubahan dengan key nama field JSON.
type Changes map[string]FieldChange

// skipFields adalah kolom teknis yang tidak perlu dicatat.
var skipFields = map[string]bool{
	"id":         true,
	"created_at": true,
	"created_by": true,
	"updated_at": true,
	"updated_by": true,
	"deleted_at": true,
	"deleted_by": true,
}

// ToMap mengubah struct menjadi map berdasarkan tag json.
func ToMap(v any) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	m := map[string]any{}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber() // agar int64 tidak kehilangan presisi
	if err := d.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

// Diff mengembalikan field yang nilainya berubah.
func Diff(before, after map[string]any) Changes {
	out := Changes{}
	for k, newVal := range after {
		if skipFields[k] {
			continue
		}
		if !reflect.DeepEqual(before[k], newVal) {
			out[k] = FieldChange{Old: before[k], New: newVal}
		}
	}
	return out
}
