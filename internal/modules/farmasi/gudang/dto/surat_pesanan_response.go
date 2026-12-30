package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// SuratPesananResponse response untuk single SuratPesanan
type SuratPesananResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type SuratPesananResponseParams struct {
	SuratPesanan *models.SuratPesanan
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToSuratPesananResponse mengubah model menjadi response
func ToSuratPesananResponse(params SuratPesananResponseParams) *SuratPesananResponse {
	return &SuratPesananResponse{
		ID:          params.SuratPesanan.ID,
		Name:        params.SuratPesanan.Name,
		Description: params.SuratPesanan.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.SuratPesanan.CreatedAt),
		UpdatedAt:   types.CustomTime(params.SuratPesanan.UpdatedAt),
	}
}

// ToSuratPesananListResponse mengubah slice model menjadi slice response
func ToSuratPesananListResponse(
	items []models.SuratPesanan,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []SuratPesananResponse {
	responses := make([]SuratPesananResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToSuratPesananResponse(SuratPesananResponseParams{
			SuratPesanan: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
