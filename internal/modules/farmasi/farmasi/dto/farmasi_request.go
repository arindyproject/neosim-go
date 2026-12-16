package dto

// CreateFarmasiRequest request body untuk membuat Farmasi baru
type CreateFarmasiRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateFarmasiRequest request body untuk update Farmasi
type UpdateFarmasiRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterFarmasiRequest request body untuk filter Farmasi
type FilterFarmasiRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"` // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
