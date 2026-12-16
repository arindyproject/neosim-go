package dto

import (

	"neosim_go/internal/modules/farmasi/farmasi/models"
	"neosim_go/internal/shared/types"
	he "neosim_go/internal/shared/httputil"
)

// FarmasiResponse response untuk single Farmasi
type FarmasiResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedBy   *he.UserData `json:"created_by"`
	UpdatedBy   *he.UserData `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type FarmasiResponseParams struct {
	Farmasi *models.Farmasi
	Creator         *he.UserData
	Updater         *he.UserData
}

// ToFarmasiResponse mengubah model menjadi response
func ToFarmasiResponse(params FarmasiResponseParams) *FarmasiResponse {
	return &FarmasiResponse{
		ID:          params.Farmasi.ID,
		Name:        params.Farmasi.Name,
		Description: params.Farmasi.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Farmasi.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Farmasi.UpdatedAt),
	}
}

// ToFarmasiListResponse mengubah slice model menjadi slice response
func ToFarmasiListResponse(
	items []models.Farmasi,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []FarmasiResponse {
	responses := make([]FarmasiResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToFarmasiResponse(FarmasiResponseParams{
			Farmasi: &m,
			Creator:    creator,
			Updater:    updater,
		}))
	}

	return responses
}
