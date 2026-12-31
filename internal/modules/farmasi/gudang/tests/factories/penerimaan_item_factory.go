package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// PenerimaanItemFactory membuat data PenerimaanItem untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type PenerimaanItemFactory struct {
	overrides map[string]interface{}
}

func NewPenerimaanItemFactory() *PenerimaanItemFactory {
	return &PenerimaanItemFactory{overrides: make(map[string]interface{})}
}

func (f *PenerimaanItemFactory) With(field string, value interface{}) *PenerimaanItemFactory {
	f.overrides[field] = value
	return f
}

func (f *PenerimaanItemFactory) Make() *models.PenerimaanItem {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("PenerimaanItem %d", idx)
	desc := fmt.Sprintf("Deskripsi PenerimaanItem %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.PenerimaanItem{
		Name:        name,
		Description: &desc,
	}
}

func (f *PenerimaanItemFactory) MakeMany(count int) []*models.PenerimaanItem {
	items := make([]*models.PenerimaanItem, count)
	for i := 0; i < count; i++ {
		items[i] = NewPenerimaanItemFactory().Make()
	}
	return items
}
