package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// PenerimaanResponse response untuk single Penerimaan
type PenerimaanResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type PenerimaanResponseParams struct {
	Penerimaan *models.Penerimaan
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToPenerimaanResponse mengubah model menjadi response
func ToPenerimaanResponse(params PenerimaanResponseParams) *PenerimaanResponse {
	return &PenerimaanResponse{
		ID:          params.Penerimaan.ID,
		Name:        params.Penerimaan.Name,
		Description: params.Penerimaan.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Penerimaan.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Penerimaan.UpdatedAt),
	}
}

// ToPenerimaanListResponse mengubah slice model menjadi slice response
func ToPenerimaanListResponse(
	items []models.Penerimaan,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []PenerimaanResponse {
	responses := make([]PenerimaanResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToPenerimaanResponse(PenerimaanResponseParams{
			Penerimaan: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
