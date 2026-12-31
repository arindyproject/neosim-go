package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// MasterSupplierFactory membuat data MasterSupplier untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type MasterSupplierFactory struct {
	overrides map[string]interface{}
}

func NewMasterSupplierFactory() *MasterSupplierFactory {
	return &MasterSupplierFactory{overrides: make(map[string]interface{})}
}

func (f *MasterSupplierFactory) With(field string, value interface{}) *MasterSupplierFactory {
	f.overrides[field] = value
	return f
}

func (f *MasterSupplierFactory) Make() *models.MasterSupplier {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("MasterSupplier %d", idx)
	desc := fmt.Sprintf("Deskripsi MasterSupplier %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.MasterSupplier{
		Name:        name,
		Description: &desc,
	}
}

func (f *MasterSupplierFactory) MakeMany(count int) []*models.MasterSupplier {
	items := make([]*models.MasterSupplier, count)
	for i := 0; i < count; i++ {
		items[i] = NewMasterSupplierFactory().Make()
	}
	return items
}
