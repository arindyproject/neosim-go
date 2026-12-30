package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

type FarmasiGudangResponse struct {
	ID                  int64            `json:"id"`
	Code                string           `json:"code"`
	Name                string           `json:"name"`
	Tipe                string           `json:"tipe"`
	Description         *string          `json:"description"`
	TerimaPembelian     bool             `json:"terima_pembelian"`
	IsAktif             bool             `json:"is_aktif"`
	SatusehatLocationID *string          `json:"satusehat_location_id"`
	CreatedBy           *he.UserData     `json:"created_by"`
	UpdatedBy           *he.UserData     `json:"updated_by"`
	CreatedAt           types.CustomTime `json:"created_at"`
	UpdatedAt           types.CustomTime `json:"updated_at"`
}

type GudangSelectResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func ToFarmasiGudangResponse(m *models.FarmasiGudang, users map[int64]*he.UserData) *FarmasiGudangResponse {
	if m == nil {
		return nil
	}
	res := &FarmasiGudangResponse{
		ID:                  m.ID,
		Code:                m.Code,
		Name:                m.Name,
		Tipe:                m.Tipe,
		Description:         m.Description,
		TerimaPembelian:     m.TerimaPembelian,
		IsAktif:             m.IsAktif != nil && *m.IsAktif,
		SatusehatLocationID: m.SatusehatLocationID,
		CreatedAt:           types.CustomTime(m.CreatedAt),
		UpdatedAt:           types.CustomTime(m.UpdatedAt),
	}
	if m.CreatedBy != nil {
		res.CreatedBy = users[*m.CreatedBy]
	}
	if m.UpdatedBy != nil {
		res.UpdatedBy = users[*m.UpdatedBy]
	}
	return res
}

func ToGudangSelectResponse(items []models.FarmasiGudang) []GudangSelectResponse {
	out := make([]GudangSelectResponse, 0, len(items))
	for _, it := range items {
		out = append(out, GudangSelectResponse{ID: it.ID, Code: it.Code, Name: it.Name})
	}
	return out
}
