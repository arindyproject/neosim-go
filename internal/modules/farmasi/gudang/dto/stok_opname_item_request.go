package dto

// CreateStokOpnameItemRequest request body untuk membuat StokOpnameItem baru
type CreateStokOpnameItemRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateStokOpnameItemRequest request body untuk update StokOpnameItem
type UpdateStokOpnameItemRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterStokOpnameItemRequest request body untuk filter StokOpnameItem
type FilterStokOpnameItemRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
