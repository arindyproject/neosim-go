package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// MasterTipePembayaranResponse response untuk single MasterTipePembayaran
type MasterTipePembayaranResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MasterTipePembayaranResponseParams struct {
	MasterTipePembayaran *models.MasterTipePembayaran
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToMasterTipePembayaranResponse mengubah model menjadi response
func ToMasterTipePembayaranResponse(params MasterTipePembayaranResponseParams) *MasterTipePembayaranResponse {
	return &MasterTipePembayaranResponse{
		ID:          params.MasterTipePembayaran.ID,
		Name:        params.MasterTipePembayaran.Name,
		Description: params.MasterTipePembayaran.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.MasterTipePembayaran.CreatedAt),
		UpdatedAt:   types.CustomTime(params.MasterTipePembayaran.UpdatedAt),
	}
}

// ToMasterTipePembayaranListResponse mengubah slice model menjadi slice response
func ToMasterTipePembayaranListResponse(
	items []models.MasterTipePembayaran,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MasterTipePembayaranResponse {
	responses := make([]MasterTipePembayaranResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMasterTipePembayaranResponse(MasterTipePembayaranResponseParams{
			MasterTipePembayaran: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
