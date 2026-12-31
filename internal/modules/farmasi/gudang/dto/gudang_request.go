package dto

type CreateFarmasiGudangRequest struct {
	Code                string  `json:"code" validate:"required,min=1,max=30"`
	Name                string  `json:"name" validate:"required,min=1,max=255"`
	Description         *string `json:"description" validate:"omitempty"`
	IsAktif             *bool   `json:"is_aktif"`
	SatusehatLocationID *string `json:"satusehat_location_id" validate:"omitempty,max=64"`
}

// Field nil tidak diubah. String kosong pada field nullable mengosongkan nilainya.
type UpdateFarmasiGudangRequest struct {
	Code                *string `json:"code" validate:"omitempty,min=1,max=30"`
	Name                *string `json:"name" validate:"omitempty,min=1,max=255"`
	Description         *string `json:"description" validate:"omitempty"`
	IsAktif             *bool   `json:"is_aktif"`
	SatusehatLocationID *string `json:"satusehat_location_id" validate:"omitempty,max=64"`
}

type FilterFarmasiGudangRequest struct {
	Code                string `query:"code"`
	Name                string `query:"name"`
	Description         string `query:"description"`
	IsAktif             *bool  `query:"is_aktif"`
	SatusehatLocationID string `query:"satusehat_location_id"`
	SortBy              string `query:"sort_by"`
	SortOrder           string `query:"sort_order"`
}
