package dto

// CreateMutasiItemRequest request body untuk membuat MutasiItem baru
type CreateMutasiItemRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateMutasiItemRequest request body untuk update MutasiItem
type UpdateMutasiItemRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterMutasiItemRequest request body untuk filter MutasiItem
type FilterMutasiItemRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
