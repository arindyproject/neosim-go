package dto

// CreateMasterSumberDanaRequest request body untuk membuat MasterSumberDana baru
type CreateMasterSumberDanaRequest struct {
	Name        string  `json:"name" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// UpdateMasterSumberDanaRequest request body untuk update MasterSumberDana
type UpdateMasterSumberDanaRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
}

// FilterMasterSumberDanaRequest request body untuk filter MasterSumberDana
type FilterMasterSumberDanaRequest struct {
	Name string `query:"name"`

	// Sorting
	SortBy    string `query:"sort_by"`  // name | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
