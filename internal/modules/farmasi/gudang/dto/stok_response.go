package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// StokResponse response untuk single Stok
type StokResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type StokResponseParams struct {
	Stok *models.Stok
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToStokResponse mengubah model menjadi response
func ToStokResponse(params StokResponseParams) *StokResponse {
	return &StokResponse{
		ID:          params.Stok.ID,
		Name:        params.Stok.Name,
		Description: params.Stok.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Stok.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Stok.UpdatedAt),
	}
}

// ToStokListResponse mengubah slice model menjadi slice response
func ToStokListResponse(
	items []models.Stok,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []StokResponse {
	responses := make([]StokResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToStokResponse(StokResponseParams{
			Stok: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
