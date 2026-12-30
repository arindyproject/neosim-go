package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// RakResponse response untuk single Rak
type RakResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type RakResponseParams struct {
	Rak *models.Rak
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToRakResponse mengubah model menjadi response
func ToRakResponse(params RakResponseParams) *RakResponse {
	return &RakResponse{
		ID:          params.Rak.ID,
		Name:        params.Rak.Name,
		Description: params.Rak.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Rak.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Rak.UpdatedAt),
	}
}

// ToRakListResponse mengubah slice model menjadi slice response
func ToRakListResponse(
	items []models.Rak,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []RakResponse {
	responses := make([]RakResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToRakResponse(RakResponseParams{
			Rak: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
