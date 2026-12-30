package dto

// CreatePenerimaanRequest request body untuk membuat Penerimaan baru
type CreatePenerimaanRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdatePenerimaanRequest request body untuk update Penerimaan
type UpdatePenerimaanRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterPenerimaanRequest request body untuk filter Penerimaan
type FilterPenerimaanRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
