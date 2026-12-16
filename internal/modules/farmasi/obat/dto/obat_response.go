package dto

import (

	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/shared/types"
	he "neosim_go/internal/shared/httputil"
)

// FarmasiObatResponse response untuk single FarmasiObat
type FarmasiObatResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedBy   *he.UserData `json:"created_by"`
	UpdatedBy   *he.UserData `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type FarmasiObatResponseParams struct {
	FarmasiObat *models.FarmasiObat
	Creator         *he.UserData
	Updater         *he.UserData
}

// ToFarmasiObatResponse mengubah model menjadi response
func ToFarmasiObatResponse(params FarmasiObatResponseParams) *FarmasiObatResponse {
	return &FarmasiObatResponse{
		ID:          params.FarmasiObat.ID,
		Name:        params.FarmasiObat.Name,
		Description: params.FarmasiObat.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.FarmasiObat.CreatedAt),
		UpdatedAt:   types.CustomTime(params.FarmasiObat.UpdatedAt),
	}
}

// ToFarmasiObatListResponse mengubah slice model menjadi slice response
func ToFarmasiObatListResponse(
	items []models.FarmasiObat,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []FarmasiObatResponse {
	responses := make([]FarmasiObatResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToFarmasiObatResponse(FarmasiObatResponseParams{
			FarmasiObat: &m,
			Creator:    creator,
			Updater:    updater,
		}))
	}

	return responses
}
