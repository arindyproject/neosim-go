package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// StokOpnameItemResponse response untuk single StokOpnameItem
type StokOpnameItemResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type StokOpnameItemResponseParams struct {
	StokOpnameItem *models.StokOpnameItem
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToStokOpnameItemResponse mengubah model menjadi response
func ToStokOpnameItemResponse(params StokOpnameItemResponseParams) *StokOpnameItemResponse {
	return &StokOpnameItemResponse{
		ID:          params.StokOpnameItem.ID,
		Name:        params.StokOpnameItem.Name,
		Description: params.StokOpnameItem.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.StokOpnameItem.CreatedAt),
		UpdatedAt:   types.CustomTime(params.StokOpnameItem.UpdatedAt),
	}
}

// ToStokOpnameItemListResponse mengubah slice model menjadi slice response
func ToStokOpnameItemListResponse(
	items []models.StokOpnameItem,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []StokOpnameItemResponse {
	responses := make([]StokOpnameItemResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToStokOpnameItemResponse(StokOpnameItemResponseParams{
			StokOpnameItem: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
