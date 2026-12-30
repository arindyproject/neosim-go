package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// MutasiResponse response untuk single Mutasi
type MutasiResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MutasiResponseParams struct {
	Mutasi *models.Mutasi
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToMutasiResponse mengubah model menjadi response
func ToMutasiResponse(params MutasiResponseParams) *MutasiResponse {
	return &MutasiResponse{
		ID:          params.Mutasi.ID,
		Name:        params.Mutasi.Name,
		Description: params.Mutasi.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Mutasi.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Mutasi.UpdatedAt),
	}
}

// ToMutasiListResponse mengubah slice model menjadi slice response
func ToMutasiListResponse(
	items []models.Mutasi,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MutasiResponse {
	responses := make([]MutasiResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMutasiResponse(MutasiResponseParams{
			Mutasi: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
