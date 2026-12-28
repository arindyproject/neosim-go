package dto

import (
	"encoding/json"

	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// ObatLogResponse response untuk single ObatLog
type ObatLogResponse struct {
	ID         int64            `json:"id"`
	ObatID     int64            `json:"obat_id"`
	Aksi       string           `json:"aksi"`
	Changes    json.RawMessage  `json:"changes"`
	Keterangan *string          `json:"keterangan"`
	CreatedBy  *he.UserData     `json:"created_by"`
	CreatedAt  types.CustomTime `json:"created_at"`
}

type ObatLogResponseParams struct {
	ObatLog *models.ObatLog
	Creator *he.UserData
}

// ToObatLogResponse mengubah model menjadi response
func ToObatLogResponse(params ObatLogResponseParams) *ObatLogResponse {
	m := params.ObatLog
	return &ObatLogResponse{
		ID:         m.ID,
		ObatID:     m.ObatID,
		Aksi:       m.Aksi,
		Changes:    json.RawMessage(m.Changes),
		Keterangan: m.Keterangan,
		CreatedBy:  params.Creator,
		CreatedAt:  types.CustomTime(m.CreatedAt),
	}
}

// ToObatLogListResponse mengubah slice model menjadi slice response
func ToObatLogListResponse(items []models.ObatLog, creatorsMap map[int64]*he.UserData) []ObatLogResponse {
	responses := make([]ObatLogResponse, 0, len(items))

	for i := range items {
		var creator *he.UserData
		if items[i].CreatedBy != nil {
			creator = creatorsMap[*items[i].CreatedBy]
		}

		responses = append(responses, *ToObatLogResponse(ObatLogResponseParams{
			ObatLog: &items[i],
			Creator: creator,
		}))
	}

	return responses
}
