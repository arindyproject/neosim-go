package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// PemusnahanResponse response untuk single Pemusnahan
type PemusnahanResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type PemusnahanResponseParams struct {
	Pemusnahan *models.Pemusnahan
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToPemusnahanResponse mengubah model menjadi response
func ToPemusnahanResponse(params PemusnahanResponseParams) *PemusnahanResponse {
	return &PemusnahanResponse{
		ID:          params.Pemusnahan.ID,
		Name:        params.Pemusnahan.Name,
		Description: params.Pemusnahan.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Pemusnahan.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Pemusnahan.UpdatedAt),
	}
}

// ToPemusnahanListResponse mengubah slice model menjadi slice response
func ToPemusnahanListResponse(
	items []models.Pemusnahan,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []PemusnahanResponse {
	responses := make([]PemusnahanResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToPemusnahanResponse(PemusnahanResponseParams{
			Pemusnahan: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
