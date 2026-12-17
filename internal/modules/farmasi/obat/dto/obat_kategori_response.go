package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatKategoriResponse response untuk single ObatKategori
type ObatKategoriResponse struct {
	ID        int64            `json:"id"`
	Code      string           `json:"code"`
	Label     string           `json:"label"`
	FHIRCode  *string          `json:"fhir_code"`
	CreatedBy *he.UserData     `json:"created_by"`
	UpdatedBy *he.UserData     `json:"updated_by"`
	CreatedAt types.CustomTime `json:"created_at"`
	UpdatedAt types.CustomTime `json:"updated_at"`
}

type ObatKategoriSimpelResponse struct {
	ID       int64   `json:"id"`
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

type ObatKategoriSelectResponse struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Label string `json:"label"`
}

type ObatKategoriResponseParams struct {
	ObatKategori *models.ObatKategori
	Creator      *he.UserData
	Updater      *he.UserData
}

func ToObatKategoriSelectResponse(items []models.ObatKategori) []ObatKategoriSelectResponse {
	responses := make([]ObatKategoriSelectResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, ObatKategoriSelectResponse{
			ID:    item.ID,
			Code:  item.Code,
			Label: item.Label,
		})
	}
	return responses
}

// ToObatKategoriResponse mengubah model menjadi response
func ToObatKategoriResponse(params ObatKategoriResponseParams) *ObatKategoriResponse {
	return &ObatKategoriResponse{
		ID:        params.ObatKategori.ID,
		Code:      params.ObatKategori.Code,
		Label:     params.ObatKategori.Label,
		FHIRCode:  params.ObatKategori.FHIRCode,
		CreatedBy: params.Creator,
		UpdatedBy: params.Updater,
		CreatedAt: types.CustomTime(params.ObatKategori.CreatedAt),
		UpdatedAt: types.CustomTime(params.ObatKategori.UpdatedAt),
	}
}

// ToObatKategoriListResponse mengubah slice model menjadi slice response
func ToObatKategoriListResponse(
	items []models.ObatKategori,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ObatKategoriResponse {
	responses := make([]ObatKategoriResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToObatKategoriResponse(ObatKategoriResponseParams{
			ObatKategori: &m,
			Creator:      creator,
			Updater:      updater,
		}))
	}

	return responses
}
