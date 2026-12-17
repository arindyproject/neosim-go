package dto

// CreateObatSatuanRequest request body untuk membuat ObatSatuan baru
type CreateObatSatuanRequest struct {
	Code     string  `json:"code" validate:"required,min=1,max=255"`
	Label    string  `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// UpdateObatSatuanRequest request body untuk update ObatSatuan
type UpdateObatSatuanRequest struct {
	Code     *string `json:"code" validate:"required,min=1,max=255"`
	Label    *string `json:"label" validate:"required,min=1,max=255"`
	FHIRCode *string `json:"fhir_code" validate:"omitempty,max=500"`
}

// FilterObatSatuanRequest request body untuk filter ObatSatuan
type FilterObatSatuanRequest struct {
	Search string `query:"search"`
	Code   string `query:"code"`
	Label  string `query:"label"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
