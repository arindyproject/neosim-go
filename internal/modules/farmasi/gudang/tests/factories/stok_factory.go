package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// StokFactory membuat data Stok untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type StokFactory struct {
	overrides map[string]interface{}
}

func NewStokFactory() *StokFactory {
	return &StokFactory{overrides: make(map[string]interface{})}
}

func (f *StokFactory) With(field string, value interface{}) *StokFactory {
	f.overrides[field] = value
	return f
}

func (f *StokFactory) Make() *models.Stok {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Stok %d", idx)
	desc := fmt.Sprintf("Deskripsi Stok %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Stok{
		Name:        name,
		Description: &desc,
	}
}

func (f *StokFactory) MakeMany(count int) []*models.Stok {
	items := make([]*models.Stok, count)
	for i := 0; i < count; i++ {
		items[i] = NewStokFactory().Make()
	}
	return items
}
