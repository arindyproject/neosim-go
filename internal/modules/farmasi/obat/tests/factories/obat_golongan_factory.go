package factories

import (
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatGolonganFactory membuat data ObatGolongan untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ObatGolonganFactory struct {
	overrides map[string]interface{}
}

func NewObatGolonganFactory() *ObatGolonganFactory {
	return &ObatGolonganFactory{overrides: make(map[string]interface{})}
}

func (f *ObatGolonganFactory) With(field string, value interface{}) *ObatGolonganFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatGolonganFactory) Make() *models.ObatGolongan {
	idx := rng.Intn(999999)
	code := fmt.Sprintf("GOL-%d", idx)
	label := fmt.Sprintf("ObatGolongan %d", idx)
	fhirCode := fmt.Sprintf("FHIR-GOL-%d", idx)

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

	return &models.ObatGolongan{
		Code:     code,
		Label:    label,
		FHIRCode: fhirPtr,
	}
}

func (f *ObatGolonganFactory) MakeMany(count int) []*models.ObatGolongan {
	items := make([]*models.ObatGolongan, count)
	for i := 0; i < count; i++ {
		items[i] = NewObatGolonganFactory().Make()
	}
	return items
}
