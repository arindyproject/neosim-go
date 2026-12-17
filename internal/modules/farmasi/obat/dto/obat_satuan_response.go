package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatSatuanResponse response untuk single ObatSatuan
type ObatSatuanResponse struct {
	ID        int64            `json:"id"`
	Code      string           `json:"code"`
	Label     string           `json:"label"`
	FHIRCode  *string          `json:"fhir_code"`
	CreatedBy *he.UserData     `json:"created_by"`
	UpdatedBy *he.UserData     `json:"updated_by"`
	CreatedAt types.CustomTime `json:"created_at"`
	UpdatedAt types.CustomTime `json:"updated_at"`
}

type ObatSatuanSimpelResponse struct {
	ID       int64   `json:"id"`
	Code     string  `json:"code"`
	Label    string  `json:"label"`
	FHIRCode *string `json:"fhir_code"`
}

type ObatSatuanSelectResponse struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Label string `json:"label"`
}

type ObatSatuanResponseParams struct {
	ObatSatuan *models.ObatSatuan
	Creator    *he.UserData
	Updater    *he.UserData
}

func ToObatSatuanSelectResponse(items []models.ObatSatuan) []ObatSatuanSelectResponse {
	responses := make([]ObatSatuanSelectResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, ObatSatuanSelectResponse{
			ID:    item.ID,
			Code:  item.Code,
			Label: item.Label,
		})
	}
	return responses
}

// ToObatSatuanResponse mengubah model menjadi response
func ToObatSatuanResponse(params ObatSatuanResponseParams) *ObatSatuanResponse {
	return &ObatSatuanResponse{
		ID:        params.ObatSatuan.ID,
		Code:      params.ObatSatuan.Code,
		Label:     params.ObatSatuan.Label,
		FHIRCode:  params.ObatSatuan.FHIRCode,
		CreatedBy: params.Creator,
		UpdatedBy: params.Updater,
		CreatedAt: types.CustomTime(params.ObatSatuan.CreatedAt),
		UpdatedAt: types.CustomTime(params.ObatSatuan.UpdatedAt),
	}
}

// ToObatSatuanListResponse mengubah slice model menjadi slice response
func ToObatSatuanListResponse(
	items []models.ObatSatuan,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ObatSatuanResponse {
	responses := make([]ObatSatuanResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToObatSatuanResponse(ObatSatuanResponseParams{
			ObatSatuan: &m,
			Creator:    creator,
			Updater:    updater,
		}))
	}

	return responses
}
