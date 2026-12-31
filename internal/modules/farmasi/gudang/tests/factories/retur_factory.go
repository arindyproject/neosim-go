package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// ReturFactory membuat data Retur untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ReturFactory struct {
	overrides map[string]interface{}
}

func NewReturFactory() *ReturFactory {
	return &ReturFactory{overrides: make(map[string]interface{})}
}

func (f *ReturFactory) With(field string, value interface{}) *ReturFactory {
	f.overrides[field] = value
	return f
}

func (f *ReturFactory) Make() *models.Retur {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Retur %d", idx)
	desc := fmt.Sprintf("Deskripsi Retur %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Retur{
		Name:        name,
		Description: &desc,
	}
}

func (f *ReturFactory) MakeMany(count int) []*models.Retur {
	items := make([]*models.Retur, count)
	for i := 0; i < count; i++ {
		items[i] = NewReturFactory().Make()
	}
	return items
}
