package factories

import (
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatSatuanFactory membuat data ObatSatuan untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ObatSatuanFactory struct {
	overrides map[string]interface{}
}

func NewObatSatuanFactory() *ObatSatuanFactory {
	return &ObatSatuanFactory{overrides: make(map[string]interface{})}
}

func (f *ObatSatuanFactory) With(field string, value interface{}) *ObatSatuanFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatSatuanFactory) Make() *models.ObatSatuan {
	idx := rng.Intn(999999)
	code := fmt.Sprintf("SAT-%d", idx)
	label := fmt.Sprintf("ObatSatuan %d", idx)
	fhirCode := fmt.Sprintf("FHIR-SAT-%d", idx)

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

	return &models.ObatSatuan{
		Code:     code,
		Label:    label,
		FHIRCode: fhirPtr,
	}
}

func (f *ObatSatuanFactory) MakeMany(count int) []*models.ObatSatuan {
	items := make([]*models.ObatSatuan, count)
	for i := 0; i < count; i++ {
		items[i] = NewObatSatuanFactory().Make()
	}
	return items
}
