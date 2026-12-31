package factories

import (
	"fmt"
	"math/rand/v2"

	"neosim_go/internal/modules/farmasi/gudang/models"
)

type FarmasiGudangFactory struct{ overrides map[string]any }

func NewFarmasiGudangFactory() *FarmasiGudangFactory {
	return &FarmasiGudangFactory{overrides: map[string]any{}}
}

// With memakai nama kolom sebagai key.
func (f *FarmasiGudangFactory) With(key string, value any) *FarmasiGudangFactory {
	f.overrides[key] = value
	return f
}

func (f *FarmasiGudangFactory) Make() *models.FarmasiGudang {
	n := rand.IntN(1_000_000_000)
	active, userID := true, int64(1)
	m := &models.FarmasiGudang{
		Code:      fmt.Sprintf("GD%d", n),
		Name:      fmt.Sprintf("Gudang %d", n),
		IsAktif:   &active,
		CreatedBy: &userID,
		UpdatedBy: &userID,
	}
	for key, value := range f.overrides {
		switch key {
		case "id":
			m.ID = value.(int64)
		case "code":
			m.Code = value.(string)
		case "name":
			m.Name = value.(string)
		case "description":
			v := value.(string)
			m.Description = &v
		case "is_aktif":
			v := value.(bool)
			m.IsAktif = &v
		case "satusehat_location_id":
			v := value.(string)
			m.SatusehatLocationID = &v
		case "created_by":
			v := value.(int64)
			m.CreatedBy = &v
		case "updated_by":
			v := value.(int64)
			m.UpdatedBy = &v
		default:
			panic("factory: kolom tidak dikenal: " + key)
		}
	}
	return m
}

func (f *FarmasiGudangFactory) MakeMany(n int) []*models.FarmasiGudang {
	out := make([]*models.FarmasiGudang, n)
	for i := range out {
		out[i] = f.Make()
	}
	return out
}
