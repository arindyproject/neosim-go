package factories

import (
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatJenisFactory membuat data ObatJenis untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ObatJenisFactory struct {
	overrides map[string]interface{}
}

func NewObatJenisFactory() *ObatJenisFactory {
	return &ObatJenisFactory{overrides: make(map[string]interface{})}
}

func (f *ObatJenisFactory) With(field string, value interface{}) *ObatJenisFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatJenisFactory) Make() *models.ObatJenis {
	idx := rng.Intn(999999)
	code := fmt.Sprintf("JNS-%d", idx)
	label := fmt.Sprintf("ObatJenis %d", idx)
	fhirCode := fmt.Sprintf("FHIR-JNS-%d", idx)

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

	return &models.ObatJenis{
		Code:     code,
		Label:    label,
		FHIRCode: fhirPtr,
	}
}

func (f *ObatJenisFactory) MakeMany(count int) []*models.ObatJenis {
	items := make([]*models.ObatJenis, count)
	for i := 0; i < count; i++ {
		items[i] = NewObatJenisFactory().Make()
	}
	return items
}
