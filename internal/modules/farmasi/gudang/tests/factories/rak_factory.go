package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// RakFactory membuat data Rak untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type RakFactory struct {
	overrides map[string]interface{}
}

func NewRakFactory() *RakFactory {
	return &RakFactory{overrides: make(map[string]interface{})}
}

func (f *RakFactory) With(field string, value interface{}) *RakFactory {
	f.overrides[field] = value
	return f
}

func (f *RakFactory) Make() *models.Rak {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Rak %d", idx)
	desc := fmt.Sprintf("Deskripsi Rak %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Rak{
		Name:        name,
		Description: &desc,
	}
}

func (f *RakFactory) MakeMany(count int) []*models.Rak {
	items := make([]*models.Rak, count)
	for i := 0; i < count; i++ {
		items[i] = NewRakFactory().Make()
	}
	return items
}
