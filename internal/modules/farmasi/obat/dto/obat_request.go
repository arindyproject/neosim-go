package dto

type CreateFarmasiObatRequest struct {
	Code          *string  `json:"code" validate:"omitempty,min=1,max=64"`
	KFCode        *string  `json:"kfa_code" validate:"omitempty,min=1,max=64"`
	FHIRCode      *string  `json:"fhir_code" validate:"omitempty,min=1,max=64"`
	BPJSCode      *string  `json:"bpjs_code" validate:"omitempty,min=1,max=64"`
	Barcode       *string  `json:"barcode" validate:"omitempty,min=1,max=64"`
	Name          string   `json:"name" validate:"required,min=1,max=255"`
	Keterangan    *string  `json:"keterangan" validate:"omitempty,max=1000"`
	Psikotropika  *bool    `json:"psikotropika" validate:"omitempty"`
	SupportBPJS   *bool    `json:"support_bpjs" validate:"omitempty"`
	SatuanBesarID int64    `json:"satuan_besar_id" validate:"required,gt=0"`
	SatuanKecilID int64    `json:"satuan_kecil_id" validate:"required,gt=0"`
	Pack          *float64 `json:"pack" validate:"omitempty,gte=0"`
	JenisID       int64    `json:"jenis_id" validate:"required,gt=0"`
	GolonganID    int64    `json:"golongan_id" validate:"required,gt=0"`
	KategoriIDs   []int64  `json:"kategori_ids" validate:"omitempty,dive,gt=0"`
	Margin        *float64 `json:"margin" validate:"omitempty,gte=0,lte=1000"`
	MarginKhusus  *float64 `json:"margin_khusus" validate:"omitempty,gte=0,lte=1000"`
	IsAktif       *bool    `json:"is_aktif" validate:"omitempty"`
	IsKronis      *bool    `json:"is_kronis" validate:"omitempty"`
	IsPRB         *bool    `json:"is_prb" validate:"omitempty"`
	IsKemo        *bool    `json:"is_kemo" validate:"omitempty"`
}

type UpdateFarmasiObatRequest struct {
	Code              *string  `json:"code" validate:"omitempty,min=1,max=64"`
	KFCode            *string  `json:"kfa_code" validate:"omitempty,min=1,max=64"`
	FHIRCode          *string  `json:"fhir_code" validate:"omitempty,min=1,max=64"`
	BPJSCode          *string  `json:"bpjs_code" validate:"omitempty,min=1,max=64"`
	Barcode           *string  `json:"barcode" validate:"omitempty,min=1,max=64"`
	Name              *string  `json:"name" validate:"omitempty,min=1,max=255"`
	Keterangan        *string  `json:"keterangan" validate:"omitempty,max=1000"`
	Psikotropika      *bool    `json:"psikotropika" validate:"omitempty"`
	SupportBPJS       *bool    `json:"support_bpjs" validate:"omitempty"`
	SatuanBesarID     *int64   `json:"satuan_besar_id" validate:"omitempty,gt=0"`
	SatuanKecilID     *int64   `json:"satuan_kecil_id" validate:"omitempty,gt=0"`
	Pack              *float64 `json:"pack" validate:"omitempty,gte=0"`
	JenisID           *int64   `json:"jenis_id" validate:"omitempty,gt=0"`
	GolonganID        *int64   `json:"golongan_id" validate:"omitempty,gt=0"`
	KategoriIDs       *[]int64 `json:"kategori_ids" validate:"omitempty,dive,gt=0"`
	Margin            *float64 `json:"margin" validate:"omitempty,gte=0,lte=1000"`
	MarginKhusus      *float64 `json:"margin_khusus" validate:"omitempty,gte=0,lte=1000"`
	ClearMarginKhusus bool     `json:"clear_margin_khusus"` // true = set margin_khusus menjadi NULL
	IsAktif           *bool    `json:"is_aktif" validate:"omitempty"`
	IsKronis          *bool    `json:"is_kronis" validate:"omitempty"`
	IsPRB             *bool    `json:"is_prb" validate:"omitempty"`
	IsKemo            *bool    `json:"is_kemo" validate:"omitempty"`

	AlasanPerubahan *string `json:"alasan_perubahan" validate:"omitempty,max=500"`
}

type DeleteFarmasiObatRequest struct {
	AlasanMenghapus *string `json:"alasan_menghapus" validate:"omitempty,max=500"`
}

type FilterFarmasiObatRequest struct {
	Code          string  `query:"code"`
	KFCode        string  `query:"kfa_code"`
	FHIRCode      string  `query:"fhir_code"`
	BPJSCode      string  `query:"bpjs_code"`
	Barcode       string  `query:"barcode"`
	Name          string  `query:"name"`
	Psikotropika  *bool   `query:"psikotropika"`
	SupportBPJS   *bool   `query:"support_bpjs"`
	SatuanBesarID *int64  `query:"satuan_besar_id"`
	SatuanKecilID *int64  `query:"satuan_kecil_id"`
	JenisID       *int64  `query:"jenis_id"`
	GolonganID    *int64  `query:"golongan_id"`
	KategoriID    *int64  `query:"kategori_id"`
	KategoriIDs   []int64 `query:"kategori_id"`
	IsAktif       *bool   `query:"is_aktif"`
	IsKronis      *bool   `query:"is_kronis"`
	IsPRB         *bool   `query:"is_prb"`
	IsKemo        *bool   `query:"is_kemo"`

	HasMarginKhusus *bool `query:"has_margin_khusus"`

	SortBy    string `query:"sort_by"`    // code | kfa_code | bpjs_code | name | barcode | margin | margin_khusus | created_at | updated_at
	SortOrder string `query:"sort_order"` // asc | desc
}
