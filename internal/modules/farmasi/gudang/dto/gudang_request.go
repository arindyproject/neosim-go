package dto

type CreateFarmasiGudangRequest struct {
	Code                string  `json:"code" validate:"required,min=1,max=30"`
	Name                string  `json:"name" validate:"required,min=1,max=255"`
	Tipe                string  `json:"tipe" validate:"omitempty,oneof=GUDANG DEPO"`
	Description         *string `json:"description" validate:"omitempty"`
	TerimaPembelian     *bool   `json:"terima_pembelian"`
	IsAktif             *bool   `json:"is_aktif"`
	SatusehatLocationID *string `json:"satusehat_location_id" validate:"omitempty,max=64"`
}

// UpdateFarmasiGudangRequest: field nil tidak diubah; string kosong mengosongkan field nullable.
type UpdateFarmasiGudangRequest struct {
	Code                *string `json:"code" validate:"omitempty,min=1,max=30"`
	Name                *string `json:"name" validate:"omitempty,min=1,max=255"`
	Tipe                *string `json:"tipe" validate:"omitempty,oneof=GUDANG DEPO"`
	Description         *string `json:"description" validate:"omitempty"`
	TerimaPembelian     *bool   `json:"terima_pembelian"`
	IsAktif             *bool   `json:"is_aktif"`
	SatusehatLocationID *string `json:"satusehat_location_id" validate:"omitempty,max=64"`
}

type FilterFarmasiGudangRequest struct {
	Code                string `query:"code"`
	Name                string `query:"name"`
	Tipe                string `query:"tipe"`
	Description         string `query:"description"`
	TerimaPembelian     *bool  `query:"terima_pembelian"`
	IsAktif             *bool  `query:"is_aktif"`
	SatusehatLocationID string `query:"satusehat_location_id"`
	SortBy              string `query:"sort_by"`
	SortOrder           string `query:"sort_order"`
}
