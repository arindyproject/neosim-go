package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatRakResponse response untuk single ObatRak
type ObatRakResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type ObatRakResponseParams struct {
	ObatRak *models.ObatRak
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToObatRakResponse mengubah model menjadi response
func ToObatRakResponse(params ObatRakResponseParams) *ObatRakResponse {
	return &ObatRakResponse{
		ID:          params.ObatRak.ID,
		Name:        params.ObatRak.Name,
		Description: params.ObatRak.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.ObatRak.CreatedAt),
		UpdatedAt:   types.CustomTime(params.ObatRak.UpdatedAt),
	}
}

// ToObatRakListResponse mengubah slice model menjadi slice response
func ToObatRakListResponse(
	items []models.ObatRak,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ObatRakResponse {
	responses := make([]ObatRakResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToObatRakResponse(ObatRakResponseParams{
			ObatRak: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
