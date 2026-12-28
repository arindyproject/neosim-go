package dto

// FilterObatLogRequest query untuk filter ObatLog
type FilterObatLogRequest struct {
	ObatID    int64  `query:"obat_id"`
	Aksi      string `query:"aksi" validate:"omitempty,oneof=CREATE UPDATE DELETE"`
	Field     string `query:"field" validate:"omitempty,oneof=name description"`
	StartDate string `query:"start_date" validate:"omitempty,datetime=2006-01-02"`
	EndDate   string `query:"end_date" validate:"omitempty,datetime=2006-01-02"`

	// Sorting berdasarkan created_at
	SortOrder string `query:"sort_order" validate:"omitempty,oneof=asc desc"`
}
