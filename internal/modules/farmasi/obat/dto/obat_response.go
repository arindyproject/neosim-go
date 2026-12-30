package dto

import (
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
)

// RefItemResponse ringkasan referensi untuk response
type RefItemResponse struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

// FarmasiObatResponse response untuk single FarmasiObat
type FarmasiObatResponse struct {
	ID       int64   `json:"id"`
	Code     *string `json:"code"`
	KFCode   *string `json:"kfa_code"`
	FHIRCode *string `json:"fhir_code"`
	BPJSCode *string `json:"bpjs_code"`
	Barcode  *string `json:"barcode"`

	Name         string  `json:"name"`
	Keterangan   *string `json:"keterangan"`
	Psikotropika bool    `json:"psikotropika"`
	SupportBPJS  bool    `json:"support_bpjs"`

	SatuanBesar *RefItemResponse `json:"satuan_besar,omitempty"`
	SatuanKecil *RefItemResponse `json:"satuan_kecil,omitempty"`
	Pack        float64          `json:"pack"`

	Jenis     *RefItemResponse  `json:"jenis,omitempty"`
	Golongan  *RefItemResponse  `json:"golongan,omitempty"`
	Kategoris []RefItemResponse `json:"kategoris,omitempty"`

	Margin       float64  `json:"margin"`
	MarginKhusus *float64 `json:"margin_khusus"`

	IsAktif  bool `json:"is_aktif"`
	IsKronis bool `json:"is_kronis"`
	IsPRB    bool `json:"is_prb"`
	IsKemo   bool `json:"is_kemo"`

	AlasanMenghapus *string          `json:"alasan_menghapus"`
	CreatedBy       *he.UserData     `json:"created_by"`
	UpdatedBy       *he.UserData     `json:"updated_by"`
	CreatedAt       types.CustomTime `json:"created_at"`
	UpdatedAt       types.CustomTime `json:"updated_at"`
}

type ObatSelectResponse struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type FarmasiObatResponseParams struct {
	FarmasiObat *models.FarmasiObat
	Creator     *he.UserData
	Updater     *he.UserData
}

func ToObatSelectResponse(items []models.FarmasiObat) []ObatSelectResponse {
	responses := make([]ObatSelectResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, ObatSelectResponse{
			ID:   item.ID,
			Code: *item.Code,
			Name: item.Name,
		})
	}
	return responses
}

// ToFarmasiObatResponse mengubah model menjadi response
func ToFarmasiObatResponse(params FarmasiObatResponseParams) *FarmasiObatResponse {
	m := params.FarmasiObat
	if m == nil {
		return nil
	}

	var satuanBesar *RefItemResponse
	if m.SatuanBesar != nil {
		satuanBesar = &RefItemResponse{ID: m.SatuanBesar.ID, Label: m.SatuanBesar.Label}
	}

	var satuanKecil *RefItemResponse
	if m.SatuanKecil != nil {
		satuanKecil = &RefItemResponse{ID: m.SatuanKecil.ID, Label: m.SatuanKecil.Label}
	}

	var jenis *RefItemResponse
	if m.Jenis != nil {
		jenis = &RefItemResponse{ID: m.Jenis.ID, Label: m.Jenis.Label}
	}

	var golongan *RefItemResponse
	if m.Golongan != nil {
		golongan = &RefItemResponse{ID: m.Golongan.ID, Label: m.Golongan.Label}
	}

	kategoriIDs := make([]int64, 0, len(m.Kategoris))
	kategoris := make([]RefItemResponse, 0, len(m.Kategoris))
	for _, k := range m.Kategoris {
		kategoriIDs = append(kategoriIDs, k.ID)
		kategoris = append(kategoris, RefItemResponse{ID: k.ID, Label: k.Label})
	}

	return &FarmasiObatResponse{
		ID: m.ID,

		FHIRCode:     m.FHIRCode,
		KFCode:       m.KFCode,
		Code:         m.Code,
		BPJSCode:     m.BPJSCode,
		Barcode:      m.Barcode,
		Name:         m.Name,
		Keterangan:   m.Keterangan,
		Psikotropika: m.Psikotropika,
		SupportBPJS:  m.SupportBPJS,

		SatuanBesar: satuanBesar,

		SatuanKecil: satuanKecil,
		Pack:        m.Pack,

		Jenis:        jenis,
		Golongan:     golongan,
		Kategoris:    kategoris,
		Margin:       m.Margin,
		MarginKhusus: m.MarginKhusus,

		IsAktif:  m.IsAktif,
		IsKronis: m.IsKronis,
		IsPRB:    m.IsPRB,
		IsKemo:   m.IsKemo,

		AlasanMenghapus: m.AlasanMenghapus,
		CreatedBy:       params.Creator,
		UpdatedBy:       params.Updater,
		CreatedAt:       types.CustomTime(m.CreatedAt),
		UpdatedAt:       types.CustomTime(m.UpdatedAt),
	}
}

// ToFarmasiObatListResponse mengubah slice model menjadi slice response
func ToFarmasiObatListResponse(
	items []models.FarmasiObat,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []FarmasiObatResponse {
	responses := make([]FarmasiObatResponse, 0, len(items))

	for _, m := range items {
		item := m
		var creator, updater *he.UserData

		if creatorsMap != nil && item.CreatedBy != nil {
			creator = creatorsMap[*item.CreatedBy]
		}
		if updatersMap != nil && item.UpdatedBy != nil {
			updater = updatersMap[*item.UpdatedBy]
		}

		res := ToFarmasiObatResponse(FarmasiObatResponseParams{
			FarmasiObat: &item,
			Creator:     creator,
			Updater:     updater,
		})
		if res != nil {
			responses = append(responses, *res)
		}
	}

	return responses
}
