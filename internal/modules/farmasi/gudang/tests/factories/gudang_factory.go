package factories

import (
	"fmt"
	"math/rand"
	"time"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// FarmasiGudangFactory membuat data FarmasiGudang untuk testing/seeding
type FarmasiGudangFactory struct {
	overrides map[string]interface{}
}

func NewFarmasiGudangFactory() *FarmasiGudangFactory {
	return &FarmasiGudangFactory{overrides: make(map[string]interface{})}
}

func (f *FarmasiGudangFactory) With(field string, value interface{}) *FarmasiGudangFactory {
	f.overrides[field] = value
	return f
}

func (f *FarmasiGudangFactory) Make() *models.FarmasiGudang {
	idx := rng.Intn(999999)
	name := fmt.Sprintf("FarmasiGudang %d", idx)
	desc := fmt.Sprintf("Deskripsi FarmasiGudang %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	createdBy := int64(rng.Intn(99) + 1)
	updatedBy := int64(rng.Intn(99) + 1)

	return &models.FarmasiGudang{
		Name:        name,
		Description: &desc,
		CreatedBy:      &createdBy,
		UpdatedBy:      &updatedBy,
	}
}

func (f *FarmasiGudangFactory) MakeMany(count int) []*models.FarmasiGudang {
	items := make([]*models.FarmasiGudang, count)
	for i := 0; i < count; i++ {
		items[i] = NewFarmasiGudangFactory().Make()
	}
	return items
}
