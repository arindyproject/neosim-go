package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// StokKartuResponse response untuk single StokKartu
type StokKartuResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type StokKartuResponseParams struct {
	StokKartu *models.StokKartu
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToStokKartuResponse mengubah model menjadi response
func ToStokKartuResponse(params StokKartuResponseParams) *StokKartuResponse {
	return &StokKartuResponse{
		ID:          params.StokKartu.ID,
		Name:        params.StokKartu.Name,
		Description: params.StokKartu.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.StokKartu.CreatedAt),
		UpdatedAt:   types.CustomTime(params.StokKartu.UpdatedAt),
	}
}

// ToStokKartuListResponse mengubah slice model menjadi slice response
func ToStokKartuListResponse(
	items []models.StokKartu,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []StokKartuResponse {
	responses := make([]StokKartuResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToStokKartuResponse(StokKartuResponseParams{
			StokKartu: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
