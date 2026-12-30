package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// SuratPesananItemResponse response untuk single SuratPesananItem
type SuratPesananItemResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type SuratPesananItemResponseParams struct {
	SuratPesananItem *models.SuratPesananItem
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToSuratPesananItemResponse mengubah model menjadi response
func ToSuratPesananItemResponse(params SuratPesananItemResponseParams) *SuratPesananItemResponse {
	return &SuratPesananItemResponse{
		ID:          params.SuratPesananItem.ID,
		Name:        params.SuratPesananItem.Name,
		Description: params.SuratPesananItem.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.SuratPesananItem.CreatedAt),
		UpdatedAt:   types.CustomTime(params.SuratPesananItem.UpdatedAt),
	}
}

// ToSuratPesananItemListResponse mengubah slice model menjadi slice response
func ToSuratPesananItemListResponse(
	items []models.SuratPesananItem,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []SuratPesananItemResponse {
	responses := make([]SuratPesananItemResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToSuratPesananItemResponse(SuratPesananItemResponseParams{
			SuratPesananItem: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
