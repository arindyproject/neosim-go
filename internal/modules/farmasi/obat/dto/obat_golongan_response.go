package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatGolonganResponse response untuk single ObatGolongan
type ObatGolonganResponse struct {
	ID        int64            `json:"id"`
	Code      string           `json:"code"`
	Label     string           `json:"label"`
	FHIRCode  *string          `json:"fhir_code"`
	CreatedBy *he.UserData     `json:"created_by"`
	UpdatedBy *he.UserData     `json:"updated_by"`
	CreatedAt types.CustomTime `json:"created_at"`
	UpdatedAt types.CustomTime `json:"updated_at"`
}

type ObatGolonganSimpelResponse struct {
	ID       int64   `json:"id"`
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

type ObatGolonganSelectResponse struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Label string `json:"label"`
}

type ObatGolonganResponseParams struct {
	ObatGolongan *models.ObatGolongan
	Creator      *he.UserData
	Updater      *he.UserData
}

func ToObatGolonganSelectResponse(items []models.ObatGolongan) []ObatGolonganSelectResponse {
	responses := make([]ObatGolonganSelectResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, ObatGolonganSelectResponse{
			ID:    item.ID,
			Code:  item.Code,
			Label: item.Label,
		})
	}
	return responses
}

// ToObatGolonganResponse mengubah model menjadi response
func ToObatGolonganResponse(params ObatGolonganResponseParams) *ObatGolonganResponse {
	return &ObatGolonganResponse{
		ID:        params.ObatGolongan.ID,
		Code:      params.ObatGolongan.Code,
		Label:     params.ObatGolongan.Label,
		FHIRCode:  params.ObatGolongan.FHIRCode,
		CreatedBy: params.Creator,
		UpdatedBy: params.Updater,
		CreatedAt: types.CustomTime(params.ObatGolongan.CreatedAt),
		UpdatedAt: types.CustomTime(params.ObatGolongan.UpdatedAt),
	}
}

// ToObatGolonganListResponse mengubah slice model menjadi slice response
func ToObatGolonganListResponse(
	items []models.ObatGolongan,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ObatGolonganResponse {
	responses := make([]ObatGolonganResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToObatGolonganResponse(ObatGolonganResponseParams{
			ObatGolongan: &m,
			Creator:      creator,
			Updater:      updater,
		}))
	}

	return responses
}
