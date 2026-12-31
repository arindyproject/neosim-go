package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// StokOpnameItemFactory membuat data StokOpnameItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type StokOpnameItemFactory struct {
	overrides map[string]interface{}
}

func NewStokOpnameItemFactory() *StokOpnameItemFactory {
	return &StokOpnameItemFactory{overrides: make(map[string]interface{})}
}

func (f *StokOpnameItemFactory) With(field string, value interface{}) *StokOpnameItemFactory {
	f.overrides[field] = value
	return f
}

func (f *StokOpnameItemFactory) Make() *models.StokOpnameItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("StokOpnameItem %d", idx)
	desc := fmt.Sprintf("Deskripsi StokOpnameItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.StokOpnameItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *StokOpnameItemFactory) MakeMany(count int) []*models.StokOpnameItem {
	items := make([]*models.StokOpnameItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewStokOpnameItemFactory().Make()
	}
	return items
}
