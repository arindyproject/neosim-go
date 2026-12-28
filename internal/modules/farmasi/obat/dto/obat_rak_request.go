package dto

// CreateObatRakRequest request body untuk membuat ObatRak baru
type CreateObatRakRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateObatRakRequest request body untuk update ObatRak
type UpdateObatRakRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterObatRakRequest request body untuk filter ObatRak
type FilterObatRakRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
