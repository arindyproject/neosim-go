package dto

// CreatePenerimaanItemRequest request body untuk membuat PenerimaanItem baru
type CreatePenerimaanItemRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdatePenerimaanItemRequest request body untuk update PenerimaanItem
type UpdatePenerimaanItemRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterPenerimaanItemRequest request body untuk filter PenerimaanItem
type FilterPenerimaanItemRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
