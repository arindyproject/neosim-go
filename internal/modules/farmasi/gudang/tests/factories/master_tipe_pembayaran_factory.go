package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MasterTipePembayaranFactory membuat data MasterTipePembayaran untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MasterTipePembayaranFactory struct {
	overrides map[string]interface{}
}

func NewMasterTipePembayaranFactory() *MasterTipePembayaranFactory {
	return &MasterTipePembayaranFactory{overrides: make(map[string]interface{})}
}

func (f *MasterTipePembayaranFactory) With(field string, value interface{}) *MasterTipePembayaranFactory {
	f.overrides[field] = value
	return f
}

func (f *MasterTipePembayaranFactory) Make() *models.MasterTipePembayaran {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("MasterTipePembayaran %d", idx)
	desc := fmt.Sprintf("Deskripsi MasterTipePembayaran %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.MasterTipePembayaran{
		Name:        name,
		Description: &desc,
	}
}

func (f *MasterTipePembayaranFactory) MakeMany(count int) []*models.MasterTipePembayaran {
	items := make([]*models.MasterTipePembayaran, count)
	for i := 0; i < count; i++ {
		items[i] = NewMasterTipePembayaranFactory().Make()
	}
	return items
}
