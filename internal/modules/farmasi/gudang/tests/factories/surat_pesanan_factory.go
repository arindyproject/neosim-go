package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// SuratPesananFactory membuat data SuratPesanan untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type SuratPesananFactory struct {
	overrides map[string]interface{}
}

func NewSuratPesananFactory() *SuratPesananFactory {
	return &SuratPesananFactory{overrides: make(map[string]interface{})}
}

func (f *SuratPesananFactory) With(field string, value interface{}) *SuratPesananFactory {
	f.overrides[field] = value
	return f
}

func (f *SuratPesananFactory) Make() *models.SuratPesanan {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("SuratPesanan %d", idx)
	desc := fmt.Sprintf("Deskripsi SuratPesanan %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.SuratPesanan{
		Name:        name,
		Description: &desc,
	}
}

func (f *SuratPesananFactory) MakeMany(count int) []*models.SuratPesanan {
	items := make([]*models.SuratPesanan, count)
	for i := 0; i < count; i++ {
		items[i] = NewSuratPesananFactory().Make()
	}
	return items
}
