package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// MasterSupplierResponse response untuk single MasterSupplier
type MasterSupplierResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MasterSupplierResponseParams struct {
	MasterSupplier *models.MasterSupplier
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToMasterSupplierResponse mengubah model menjadi response
func ToMasterSupplierResponse(params MasterSupplierResponseParams) *MasterSupplierResponse {
	return &MasterSupplierResponse{
		ID:          params.MasterSupplier.ID,
		Name:        params.MasterSupplier.Name,
		Description: params.MasterSupplier.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.MasterSupplier.CreatedAt),
		UpdatedAt:   types.CustomTime(params.MasterSupplier.UpdatedAt),
	}
}

// ToMasterSupplierListResponse mengubah slice model menjadi slice response
func ToMasterSupplierListResponse(
	items []models.MasterSupplier,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MasterSupplierResponse {
	responses := make([]MasterSupplierResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMasterSupplierResponse(MasterSupplierResponseParams{
			MasterSupplier: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
