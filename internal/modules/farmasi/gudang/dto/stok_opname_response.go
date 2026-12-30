package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// StokOpnameResponse response untuk single StokOpname
type StokOpnameResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type StokOpnameResponseParams struct {
	StokOpname *models.StokOpname
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToStokOpnameResponse mengubah model menjadi response
func ToStokOpnameResponse(params StokOpnameResponseParams) *StokOpnameResponse {
	return &StokOpnameResponse{
		ID:          params.StokOpname.ID,
		Name:        params.StokOpname.Name,
		Description: params.StokOpname.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.StokOpname.CreatedAt),
		UpdatedAt:   types.CustomTime(params.StokOpname.UpdatedAt),
	}
}

// ToStokOpnameListResponse mengubah slice model menjadi slice response
func ToStokOpnameListResponse(
	items []models.StokOpname,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []StokOpnameResponse {
	responses := make([]StokOpnameResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToStokOpnameResponse(StokOpnameResponseParams{
			StokOpname: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
