package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MutasiFactory membuat data Mutasi untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MutasiFactory struct {
	overrides map[string]interface{}
}

func NewMutasiFactory() *MutasiFactory {
	return &MutasiFactory{overrides: make(map[string]interface{})}
}

func (f *MutasiFactory) With(field string, value interface{}) *MutasiFactory {
	f.overrides[field] = value
	return f
}

func (f *MutasiFactory) Make() *models.Mutasi {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Mutasi %d", idx)
	desc := fmt.Sprintf("Deskripsi Mutasi %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Mutasi{
		Name:        name,
		Description: &desc,
	}
}

func (f *MutasiFactory) MakeMany(count int) []*models.Mutasi {
	items := make([]*models.Mutasi, count)
	for i := 0; i < count; i++ {
		items[i] = NewMutasiFactory().Make()
	}
	return items
}
