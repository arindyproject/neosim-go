package factories

import (
	"fmt"
	"math/rand"
	"time"

	"neosim_go/internal/modules/farmasi/obat/models"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// FarmasiObatFactory membuat data FarmasiObat untuk testing/seeding
type FarmasiObatFactory struct {
	overrides map[string]interface{}
}

func NewFarmasiObatFactory() *FarmasiObatFactory {
	return &FarmasiObatFactory{overrides: make(map[string]interface{})}
}

func (f *FarmasiObatFactory) With(field string, value interface{}) *FarmasiObatFactory {
	f.overrides[field] = value
	return f
}

func (f *FarmasiObatFactory) Make() *models.FarmasiObat {
	idx := rng.Intn(999999)
	name := fmt.Sprintf("FarmasiObat %d", idx)
	desc := fmt.Sprintf("Deskripsi FarmasiObat %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	createdBy := int64(rng.Intn(99) + 1)
	updatedBy := int64(rng.Intn(99) + 1)

	return &models.FarmasiObat{
		Name:        name,
		Description: &desc,
		CreatedBy:      &createdBy,
		UpdatedBy:      &updatedBy,
	}
}

func (f *FarmasiObatFactory) MakeMany(count int) []*models.FarmasiObat {
	items := make([]*models.FarmasiObat, count)
	for i := 0; i < count; i++ {
		items[i] = NewFarmasiObatFactory().Make()
	}
	return items
}
