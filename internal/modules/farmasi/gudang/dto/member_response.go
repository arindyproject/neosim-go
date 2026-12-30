package dto

import (
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// MemberResponse response untuk single Member
type MemberResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MemberResponseParams struct {
	Member *models.Member
	Creator       *he.UserData
	Updater       *he.UserData
}

// ToMemberResponse mengubah model menjadi response
func ToMemberResponse(params MemberResponseParams) *MemberResponse {
	return &MemberResponse{
		ID:          params.Member.ID,
		Name:        params.Member.Name,
		Description: params.Member.Description,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(params.Member.CreatedAt),
		UpdatedAt:   types.CustomTime(params.Member.UpdatedAt),
	}
}

// ToMemberListResponse mengubah slice model menjadi slice response
func ToMemberListResponse(
	items []models.Member,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MemberResponse {
	responses := make([]MemberResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMemberResponse(MemberResponseParams{
			Member: &m,
			Creator:         creator,
			Updater:         updater,
		}))
	}

	return responses
}
