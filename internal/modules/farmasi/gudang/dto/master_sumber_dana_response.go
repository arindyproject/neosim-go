package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// MasterSumberDanaResponse response untuk single MasterSumberDana
type MasterSumberDanaResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MasterSumberDanaResponseParams struct {
	MasterSumberDana *models.MasterSumberDana
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToMasterSumberDanaResponse mengubah model menjadi response
func ToMasterSumberDanaResponse(params MasterSumberDanaResponseParams) *MasterSumberDanaResponse {
	return &MasterSumberDanaResponse{
		ID:          params.MasterSumberDana.ID,
		Name:        params.MasterSumberDana.Name,
		Description: params.MasterSumberDana.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.MasterSumberDana.CreatedAt),
		UpdatedAt:   types.CustomTime(params.MasterSumberDana.UpdatedAt),
	}
}

// ToMasterSumberDanaListResponse mengubah slice model menjadi slice response
func ToMasterSumberDanaListResponse(
	items []models.MasterSumberDana,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MasterSumberDanaResponse {
	responses := make([]MasterSumberDanaResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMasterSumberDanaResponse(MasterSumberDanaResponseParams{
			MasterSumberDana: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
