package factories

import (
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatKategoriFactory membuat data ObatKategori untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ObatKategoriFactory struct {
	overrides map[string]interface{}
}

func NewObatKategoriFactory() *ObatKategoriFactory {
	return &ObatKategoriFactory{overrides: make(map[string]interface{})}
}

func (f *ObatKategoriFactory) With(field string, value interface{}) *ObatKategoriFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatKategoriFactory) Make() *models.ObatKategori {
	idx := rng.Intn(999999)
	code := fmt.Sprintf("KAT-%d", idx)
	label := fmt.Sprintf("ObatKategori %d", idx)
	fhirCode := fmt.Sprintf("FHIR-KAT-%d", idx)

	if v, ok := f.overrides["code"]; ok {
		code = v.(string)
	}
	if v, ok := f.overrides["label"]; ok {
		label = v.(string)
	}
	if v, ok := f.overrides["fhir_code"]; ok {
		if v == nil {
			fhirCode = ""
		} else {
			fhirCode = v.(string)
		}
	}

	var fhirPtr *string
	if fhirCode != "" {
		fhirPtr = &fhirCode
	}

	return &models.ObatKategori{
		Code:     code,
		Label:    label,
		FHIRCode: fhirPtr,
	}
}

func (f *ObatKategoriFactory) MakeMany(count int) []*models.ObatKategori {
	items := make([]*models.ObatKategori, count)
	for i := 0; i < count; i++ {
		items[i] = NewObatKategoriFactory().Make()
	}
	return items
}
