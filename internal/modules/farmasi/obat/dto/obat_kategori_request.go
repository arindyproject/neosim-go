package dto

// CreateObatKategoriRequest request body untuk membuat ObatKategori baru
type CreateObatKategoriRequest struct {
	Code     string  `json:"code" validate:"required,min=1,max=255"`
	Label    string  `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// UpdateObatKategoriRequest request body untuk update ObatKategori
type UpdateObatKategoriRequest struct {
	Code     *string `json:"code" validate:"required,min=1,max=255"`
	Label    *string `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// FilterObatKategoriRequest request body untuk filter ObatKategori
type FilterObatKategoriRequest struct {
	Search string `query:"search"`
	Code   string `query:"code"`
	Label  string `query:"label"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
