package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// StokOpnameFactory membuat data StokOpname untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type StokOpnameFactory struct {
	overrides map[string]interface{}
}

func NewStokOpnameFactory() *StokOpnameFactory {
	return &StokOpnameFactory{overrides: make(map[string]interface{})}
}

func (f *StokOpnameFactory) With(field string, value interface{}) *StokOpnameFactory {
	f.overrides[field] = value
	return f
}

func (f *StokOpnameFactory) Make() *models.StokOpname {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("StokOpname %d", idx)
	desc := fmt.Sprintf("Deskripsi StokOpname %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.StokOpname{
		Name:        name,
		Description: &desc,
	}
}

func (f *StokOpnameFactory) MakeMany(count int) []*models.StokOpname {
	items := make([]*models.StokOpname, count)
	for i := 0; i < count; i++ {
		items[i] = NewStokOpnameFactory().Make()
	}
	return items
}
