package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// PemusnahanItemResponse response untuk single PemusnahanItem
type PemusnahanItemResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type PemusnahanItemResponseParams struct {
	PemusnahanItem *models.PemusnahanItem
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToPemusnahanItemResponse mengubah model menjadi response
func ToPemusnahanItemResponse(params PemusnahanItemResponseParams) *PemusnahanItemResponse {
	return &PemusnahanItemResponse{
		ID:          params.PemusnahanItem.ID,
		Name:        params.PemusnahanItem.Name,
		Description: params.PemusnahanItem.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.PemusnahanItem.CreatedAt),
		UpdatedAt:   types.CustomTime(params.PemusnahanItem.UpdatedAt),
	}
}

// ToPemusnahanItemListResponse mengubah slice model menjadi slice response
func ToPemusnahanItemListResponse(
	items []models.PemusnahanItem,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []PemusnahanItemResponse {
	responses := make([]PemusnahanItemResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToPemusnahanItemResponse(PemusnahanItemResponseParams{
			PemusnahanItem: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
