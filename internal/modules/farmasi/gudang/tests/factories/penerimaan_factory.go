package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// PenerimaanFactory membuat data Penerimaan untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type PenerimaanFactory struct {
	overrides map[string]interface{}
}

func NewPenerimaanFactory() *PenerimaanFactory {
	return &PenerimaanFactory{overrides: make(map[string]interface{})}
}

func (f *PenerimaanFactory) With(field string, value interface{}) *PenerimaanFactory {
	f.overrides[field] = value
	return f
}

func (f *PenerimaanFactory) Make() *models.Penerimaan {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Penerimaan %d", idx)
	desc := fmt.Sprintf("Deskripsi Penerimaan %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Penerimaan{
		Name:        name,
		Description: &desc,
	}
}

func (f *PenerimaanFactory) MakeMany(count int) []*models.Penerimaan {
	items := make([]*models.Penerimaan, count)
	for i := 0; i < count; i++ {
		items[i] = NewPenerimaanFactory().Make()
	}
	return items
}
