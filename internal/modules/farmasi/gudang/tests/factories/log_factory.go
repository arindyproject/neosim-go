package factories

import (
	"fmt"
	"math/rand"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

// LogFactory membuat data Log untuk testing/seeding.
// Memakai 'rng' package-level yang sudah dideklarasikan di factory entitas
// utama sub-module ini.
type LogFactory struct {
	overrides map[string]interface{}
}

func NewLogFactory() *LogFactory {
	return &LogFactory{overrides: make(map[string]interface{})}
}

func (f *LogFactory) With(field string, value interface{}) *LogFactory {
	f.overrides[field] = value
	return f
}

func (f *LogFactory) Make() *models.Log {
	idx := rand.Intn(999999)
	name := fmt.Sprintf("Log %d", idx)
	desc := fmt.Sprintf("Deskripsi Log %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}

	return &models.Log{
		Name:        name,
		Description: &desc,
	}
}

func (f *LogFactory) MakeMany(count int) []*models.Log {
	items := make([]*models.Log, count)
	for i := 0; i < count; i++ {
		items[i] = NewLogFactory().Make()
	}
	return items
}
