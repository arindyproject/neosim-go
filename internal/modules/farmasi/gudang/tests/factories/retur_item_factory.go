package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// ReturItemFactory membuat data ReturItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type ReturItemFactory struct {
	overrides map[string]interface{}
}

func NewReturItemFactory() *ReturItemFactory {
	return &ReturItemFactory{overrides: make(map[string]interface{})}
}

func (f *ReturItemFactory) With(field string, value interface{}) *ReturItemFactory {
	f.overrides[field] = value
	return f
}

func (f *ReturItemFactory) Make() *models.ReturItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("ReturItem %d", idx)
	desc := fmt.Sprintf("Deskripsi ReturItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.ReturItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *ReturItemFactory) MakeMany(count int) []*models.ReturItem {
	items := make([]*models.ReturItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewReturItemFactory().Make()
	}
	return items
}
