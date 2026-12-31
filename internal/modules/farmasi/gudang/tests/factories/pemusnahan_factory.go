package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// PemusnahanFactory membuat data Pemusnahan untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type PemusnahanFactory struct {
	overrides map[string]interface{}
}

func NewPemusnahanFactory() *PemusnahanFactory {
	return &PemusnahanFactory{overrides: make(map[string]interface{})}
}

func (f *PemusnahanFactory) With(field string, value interface{}) *PemusnahanFactory {
	f.overrides[field] = value
	return f
}

func (f *PemusnahanFactory) Make() *models.Pemusnahan {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Pemusnahan %d", idx)
	desc := fmt.Sprintf("Deskripsi Pemusnahan %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Pemusnahan{
		Name:        name,
		Description: &desc,
	}
}

func (f *PemusnahanFactory) MakeMany(count int) []*models.Pemusnahan {
	items := make([]*models.Pemusnahan, count)
	for i := 0; i < count; i++ {
		items[i] = NewPemusnahanFactory().Make()
	}
	return items
}
