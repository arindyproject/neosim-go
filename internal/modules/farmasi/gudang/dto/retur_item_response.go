package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ReturItemResponse response untuk single ReturItem
type ReturItemResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type ReturItemResponseParams struct {
	ReturItem *models.ReturItem
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToReturItemResponse mengubah model menjadi response
func ToReturItemResponse(params ReturItemResponseParams) *ReturItemResponse {
	return &ReturItemResponse{
		ID:          params.ReturItem.ID,
		Name:        params.ReturItem.Name,
		Description: params.ReturItem.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.ReturItem.CreatedAt),
		UpdatedAt:   types.CustomTime(params.ReturItem.UpdatedAt),
	}
}

// ToReturItemListResponse mengubah slice model menjadi slice response
func ToReturItemListResponse(
	items []models.ReturItem,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ReturItemResponse {
	responses := make([]ReturItemResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToReturItemResponse(ReturItemResponseParams{
			ReturItem: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
