package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MasterSumberDanaFactory membuat data MasterSumberDana untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MasterSumberDanaFactory struct {
	overrides map[string]interface{}
}

func NewMasterSumberDanaFactory() *MasterSumberDanaFactory {
	return &MasterSumberDanaFactory{overrides: make(map[string]interface{})}
}

func (f *MasterSumberDanaFactory) With(field string, value interface{}) *MasterSumberDanaFactory {
	f.overrides[field] = value
	return f
}

func (f *MasterSumberDanaFactory) Make() *models.MasterSumberDana {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("MasterSumberDana %d", idx)
	desc := fmt.Sprintf("Deskripsi MasterSumberDana %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.MasterSumberDana{
		Name:        name,
		Description: &desc,
	}
}

func (f *MasterSumberDanaFactory) MakeMany(count int) []*models.MasterSumberDana {
	items := make([]*models.MasterSumberDana, count)
	for i := 0; i < count; i++ {
		items[i] = NewMasterSumberDanaFactory().Make()
	}
	return items
}
