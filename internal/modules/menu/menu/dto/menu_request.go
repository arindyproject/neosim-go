// dto/menu_request.go
package dto

// CreateMenuRequest request body untuk membuat Menu baru
type CreateMenuRequest struct {
	Name        string   `json:"name" validate:"required,min=1,max=255"`
	Link        *string  `json:"link" validate:"omitempty,max=255"`
	Icon        *string  `json:"icon" validate:"omitempty,max=255"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	ParentID    *int64   `json:"parent_id"`
	Order       int      `json:"order"`
	IsActive    *bool    `json:"is_active"` // pointer agar default true bisa dibedakan
}

// UpdateMenuRequest request body untuk update Menu
type UpdateMenuRequest struct {
	Name        *string   `json:"name" validate:"omitempty,min=1,max=255"`
	Link        *string   `json:"link" validate:"omitempty,max=255"`
	Icon        *string   `json:"icon" validate:"omitempty,max=255"`
	Roles       *[]string `json:"roles"`
	Permissions *[]string `json:"permissions"`
	ParentID    *int64    `json:"parent_id"`
	Order       *int      `json:"order"`
	IsActive    *bool     `json:"is_active"`
}

// FilterMenuRequest request body untuk filter Menu
type FilterMenuRequest struct {
	Name string `query:"name"`

	IsActive *bool  `query:"is_active"`
	ParentID *int64 `query:"parent_id"`

	// Sorting
	SortBy    string `query:"sort_by"`    // name | order | is_active | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
