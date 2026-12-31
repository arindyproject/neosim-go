package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// StokKartuFactory membuat data StokKartu untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type StokKartuFactory struct {
	overrides map[string]interface{}
}

func NewStokKartuFactory() *StokKartuFactory {
	return &StokKartuFactory{overrides: make(map[string]interface{})}
}

func (f *StokKartuFactory) With(field string, value interface{}) *StokKartuFactory {
	f.overrides[field] = value
	return f
}

func (f *StokKartuFactory) Make() *models.StokKartu {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("StokKartu %d", idx)
	desc := fmt.Sprintf("Deskripsi StokKartu %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.StokKartu{
		Name:        name,
		Description: &desc,
	}
}

func (f *StokKartuFactory) MakeMany(count int) []*models.StokKartu {
	items := make([]*models.StokKartu, count)
	for i := 0; i < count; i++ {
		items[i] = NewStokKartuFactory().Make()
	}
	return items
}
