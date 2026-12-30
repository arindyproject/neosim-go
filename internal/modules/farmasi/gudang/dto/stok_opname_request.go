package dto

// CreateStokOpnameRequest request body untuk membuat StokOpname baru
type CreateStokOpnameRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateStokOpnameRequest request body untuk update StokOpname
type UpdateStokOpnameRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterStokOpnameRequest request body untuk filter StokOpname
type FilterStokOpnameRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
