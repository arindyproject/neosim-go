package dto

// CreatePemusnahanRequest request body untuk membuat Pemusnahan baru
type CreatePemusnahanRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdatePemusnahanRequest request body untuk update Pemusnahan
type UpdatePemusnahanRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterPemusnahanRequest request body untuk filter Pemusnahan
type FilterPemusnahanRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
