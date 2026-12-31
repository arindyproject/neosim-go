package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MutasiItemFactory membuat data MutasiItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MutasiItemFactory struct {
	overrides map[string]interface{}
}

func NewMutasiItemFactory() *MutasiItemFactory {
	return &MutasiItemFactory{overrides: make(map[string]interface{})}
}

func (f *MutasiItemFactory) With(field string, value interface{}) *MutasiItemFactory {
	f.overrides[field] = value
	return f
}

func (f *MutasiItemFactory) Make() *models.MutasiItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("MutasiItem %d", idx)
	desc := fmt.Sprintf("Deskripsi MutasiItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.MutasiItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *MutasiItemFactory) MakeMany(count int) []*models.MutasiItem {
	items := make([]*models.MutasiItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewMutasiItemFactory().Make()
	}
	return items
}
