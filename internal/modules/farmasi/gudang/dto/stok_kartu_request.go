package dto

// CreateStokKartuRequest request body untuk membuat StokKartu baru
type CreateStokKartuRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateStokKartuRequest request body untuk update StokKartu
type UpdateStokKartuRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterStokKartuRequest request body untuk filter StokKartu
type FilterStokKartuRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
