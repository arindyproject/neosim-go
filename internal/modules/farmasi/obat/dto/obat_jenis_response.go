package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatJenisResponse response untuk single ObatJenis
type ObatJenisResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type ObatJenisResponseParams struct {
	ObatJenis *models.ObatJenis
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToObatJenisResponse mengubah model menjadi response
func ToObatJenisResponse(params ObatJenisResponseParams) *ObatJenisResponse {
	return &ObatJenisResponse{
		ID:          params.ObatJenis.ID,
		Name:        params.ObatJenis.Name,
		Description: params.ObatJenis.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.ObatJenis.CreatedAt),
		UpdatedAt:   types.CustomTime(params.ObatJenis.UpdatedAt),
	}
}

// ToObatJenisListResponse mengubah slice model menjadi slice response
func ToObatJenisListResponse(
	items []models.ObatJenis,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []ObatJenisResponse {
	responses := make([]ObatJenisResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToObatJenisResponse(ObatJenisResponseParams{
			ObatJenis: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
