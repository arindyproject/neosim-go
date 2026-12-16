package dto

// CreateObatJenisRequest request body untuk membuat ObatJenis baru
type CreateObatJenisRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateObatJenisRequest request body untuk update ObatJenis
type UpdateObatJenisRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterObatJenisRequest request body untuk filter ObatJenis
type FilterObatJenisRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
