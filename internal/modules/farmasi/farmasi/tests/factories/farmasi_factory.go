package factories

import (
	"fmt"
	"math/rand"
	"time"

	"neosim_go/internal/modules/farmasi/farmasi/models"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// FarmasiFactory membuat data Farmasi untuk testing/seeding
type FarmasiFactory struct {
	overrides map[string]interface{}
}

func NewFarmasiFactory() *FarmasiFactory {
	return &FarmasiFactory{overrides: make(map[string]interface{})}
}

func (f *FarmasiFactory) With(field string, value interface{}) *FarmasiFactory {
	f.overrides[field] = value
	return f
}

func (f *FarmasiFactory) Make() *models.Farmasi {
	idx := rng.Intn(999999)
	name := fmt.Sprintf("Farmasi %d", idx)
	desc := fmt.Sprintf("Deskripsi Farmasi %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	createdBy := int64(rng.Intn(99) + 1)
	updatedBy := int64(rng.Intn(99) + 1)

	return &models.Farmasi{
		Name:        name,
		Description: &desc,
		CreatedBy:      &createdBy,
		UpdatedBy:      &updatedBy,
	}
}

func (f *FarmasiFactory) MakeMany(count int) []*models.Farmasi {
	items := make([]*models.Farmasi, count)
	for i := 0; i < count; i++ {
		items[i] = NewFarmasiFactory().Make()
	}
	return items
}
