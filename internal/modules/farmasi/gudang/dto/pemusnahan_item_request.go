package dto

// CreatePemusnahanItemRequest request body untuk membuat PemusnahanItem baru
type CreatePemusnahanItemRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdatePemusnahanItemRequest request body untuk update PemusnahanItem
type UpdatePemusnahanItemRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterPemusnahanItemRequest request body untuk filter PemusnahanItem
type FilterPemusnahanItemRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
