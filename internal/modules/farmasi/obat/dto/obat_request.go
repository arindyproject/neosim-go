package dto

// CreateFarmasiObatRequest request body untuk membuat FarmasiObat baru
type CreateFarmasiObatRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateFarmasiObatRequest request body untuk update FarmasiObat
type UpdateFarmasiObatRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterFarmasiObatRequest request body untuk filter FarmasiObat
type FilterFarmasiObatRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
