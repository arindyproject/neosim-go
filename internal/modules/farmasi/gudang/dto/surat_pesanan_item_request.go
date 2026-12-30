package dto

// CreateSuratPesananItemRequest request body untuk membuat SuratPesananItem baru
type CreateSuratPesananItemRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateSuratPesananItemRequest request body untuk update SuratPesananItem
type UpdateSuratPesananItemRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterSuratPesananItemRequest request body untuk filter SuratPesananItem
type FilterSuratPesananItemRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
