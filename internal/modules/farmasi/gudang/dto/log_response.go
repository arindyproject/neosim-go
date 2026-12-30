package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// LogResponse response untuk single Log
type LogResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type LogResponseParams struct {
	Log *models.Log
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToLogResponse mengubah model menjadi response
func ToLogResponse(params LogResponseParams) *LogResponse {
	return &LogResponse{
		ID:          params.Log.ID,
		Name:        params.Log.Name,
		Description: params.Log.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Log.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Log.UpdatedAt),
	}
}

// ToLogListResponse mengubah slice model menjadi slice response
func ToLogListResponse(
	items []models.Log,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []LogResponse {
	responses := make([]LogResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToLogResponse(LogResponseParams{
			Log: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
