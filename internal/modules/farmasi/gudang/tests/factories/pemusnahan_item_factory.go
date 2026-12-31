package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// PemusnahanItemFactory membuat data PemusnahanItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type PemusnahanItemFactory struct {
	overrides map[string]interface{}
}

func NewPemusnahanItemFactory() *PemusnahanItemFactory {
	return &PemusnahanItemFactory{overrides: make(map[string]interface{})}
}

func (f *PemusnahanItemFactory) With(field string, value interface{}) *PemusnahanItemFactory {
	f.overrides[field] = value
	return f
}

func (f *PemusnahanItemFactory) Make() *models.PemusnahanItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("PemusnahanItem %d", idx)
	desc := fmt.Sprintf("Deskripsi PemusnahanItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.PemusnahanItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *PemusnahanItemFactory) MakeMany(count int) []*models.PemusnahanItem {
	items := make([]*models.PemusnahanItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewPemusnahanItemFactory().Make()
	}
	return items
}
