package dto

// CreateObatGolonganRequest request body untuk membuat ObatGolongan baru
type CreateObatGolonganRequest struct {
	Code     string  `json:"code" validate:"required,min=1,max=255"`
	Label    string  `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// UpdateObatGolonganRequest request body untuk update ObatGolongan
type UpdateObatGolonganRequest struct {
	Code     *string `json:"code" validate:"required,min=1,max=255"`
	Label    *string `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// FilterObatGolonganRequest request body untuk filter ObatGolongan
type FilterObatGolonganRequest struct {
	Search string `query:"search"`
	Code   string `query:"code"`
	Label  string `query:"label"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
