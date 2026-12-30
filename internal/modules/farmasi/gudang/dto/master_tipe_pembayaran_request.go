package dto

// CreateMasterTipePembayaranRequest request body untuk membuat MasterTipePembayaran baru
type CreateMasterTipePembayaranRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateMasterTipePembayaranRequest request body untuk update MasterTipePembayaran
type UpdateMasterTipePembayaranRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterMasterTipePembayaranRequest request body untuk filter MasterTipePembayaran
type FilterMasterTipePembayaranRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
