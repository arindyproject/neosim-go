package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// PenerimaanItemResponse response untuk single PenerimaanItem
type PenerimaanItemResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type PenerimaanItemResponseParams struct {
	PenerimaanItem *models.PenerimaanItem
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToPenerimaanItemResponse mengubah model menjadi response
func ToPenerimaanItemResponse(params PenerimaanItemResponseParams) *PenerimaanItemResponse {
	return &PenerimaanItemResponse{
		ID:          params.PenerimaanItem.ID,
		Name:        params.PenerimaanItem.Name,
		Description: params.PenerimaanItem.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.PenerimaanItem.CreatedAt),
		UpdatedAt:   types.CustomTime(params.PenerimaanItem.UpdatedAt),
	}
}

// ToPenerimaanItemListResponse mengubah slice model menjadi slice response
func ToPenerimaanItemListResponse(
	items []models.PenerimaanItem,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []PenerimaanItemResponse {
	responses := make([]PenerimaanItemResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToPenerimaanItemResponse(PenerimaanItemResponseParams{
			PenerimaanItem: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
