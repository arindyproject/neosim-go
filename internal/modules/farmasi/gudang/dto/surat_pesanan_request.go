package dto

// CreateSuratPesananRequest request body untuk membuat SuratPesanan baru
type CreateSuratPesananRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateSuratPesananRequest request body untuk update SuratPesanan
type UpdateSuratPesananRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterSuratPesananRequest request body untuk filter SuratPesanan
type FilterSuratPesananRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
