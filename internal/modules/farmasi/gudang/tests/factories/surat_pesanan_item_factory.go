package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// SuratPesananItemFactory membuat data SuratPesananItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type SuratPesananItemFactory struct {
	overrides map[string]interface{}
}

func NewSuratPesananItemFactory() *SuratPesananItemFactory {
	return &SuratPesananItemFactory{overrides: make(map[string]interface{})}
}

func (f *SuratPesananItemFactory) With(field string, value interface{}) *SuratPesananItemFactory {
	f.overrides[field] = value
	return f
}

func (f *SuratPesananItemFactory) Make() *models.SuratPesananItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("SuratPesananItem %d", idx)
	desc := fmt.Sprintf("Deskripsi SuratPesananItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.SuratPesananItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *SuratPesananItemFactory) MakeMany(count int) []*models.SuratPesananItem {
	items := make([]*models.SuratPesananItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewSuratPesananItemFactory().Make()
	}
	return items
}
