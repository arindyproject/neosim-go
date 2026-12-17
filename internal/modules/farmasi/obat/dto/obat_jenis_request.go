package dto

// CreateObatJenisRequest request body untuk membuat ObatJenis baru
type CreateObatJenisRequest struct {
	Code     string  `json:"code" validate:"required,min=1,max=255"`
	Label    string  `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// UpdateObatJenisRequest request body untuk update ObatJenis
type UpdateObatJenisRequest struct {
	Code     *string `json:"code" validate:"required,min=1,max=255"`
	Label    *string `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// FilterObatJenisRequest request body untuk filter ObatJenis
type FilterObatJenisRequest struct {
	Search string `query:"search"`
	Code   string `query:"code"`
	Label  string `query:"label"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
