package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ReturResponse response untuk single Retur
type ReturResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type ReturResponseParams struct {
	Retur *models.Retur
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToReturResponse mengubah model menjadi response
func ToReturResponse(params ReturResponseParams) *ReturResponse {
	return &ReturResponse{
		ID:          params.Retur.ID,
		Name:        params.Retur.Name,
		Description: params.Retur.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Retur.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Retur.UpdatedAt),
	}
}

// ToReturListResponse mengubah slice model menjadi slice response
func ToReturListResponse(
	items []models.Retur,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ReturResponse {
	responses := make([]ReturResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToReturResponse(ReturResponseParams{
			Retur: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
