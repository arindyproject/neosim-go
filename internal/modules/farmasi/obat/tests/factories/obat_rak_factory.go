package factories

import (
	"fmt"

	"neosim_go/internal/modules/farmasi/obat/models"
)

// ObatRakFactory membuat data ObatRak untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ObatRakFactory struct {
	overrides map[string]interface{}
}

func NewObatRakFactory() *ObatRakFactory {
	return &ObatRakFactory{overrides: make(map[string]interface{})}
}

func (f *ObatRakFactory) With(field string, value interface{}) *ObatRakFactory {
	f.overrides[field] = value
	return f
}

func (f *ObatRakFactory) Make() *models.ObatRak {
	idx := rng.Intn(999999)
	name := fmt.Sprintf("ObatRak %d", idx)
	desc := fmt.Sprintf("Deskripsi ObatRak %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.ObatRak{
		Name:        name,
		Description: &desc,
	}
}

func (f *ObatRakFactory) MakeMany(count int) []*models.ObatRak {
	items := make([]*models.ObatRak, count)
	for i := 0; i < count; i++ {
		items[i] = NewObatRakFactory().Make()
	}
	return items
}
