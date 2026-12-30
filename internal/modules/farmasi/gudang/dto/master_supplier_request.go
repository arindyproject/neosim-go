package dto

// CreateMasterSupplierRequest request body untuk membuat MasterSupplier baru
type CreateMasterSupplierRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateMasterSupplierRequest request body untuk update MasterSupplier
type UpdateMasterSupplierRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterMasterSupplierRequest request body untuk filter MasterSupplier
type FilterMasterSupplierRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
