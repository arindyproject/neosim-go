package factories

import (
	"fmt"
	"math/rand"
	"time"

	"neosim_go/internal/modules/farmasi/obat/models"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

type FarmasiObatFactory struct {
	overrides map[string]interface{}
}

func NewFarmasiObatFactory() *FarmasiObatFactory {
	return &FarmasiObatFactory{overrides: make(map[string]interface{})}
}

func (f *FarmasiObatFactory) With(field string, value interface{}) *FarmasiObatFactory {
	f.overrides[field] = value
	return f
}

func (f *FarmasiObatFactory) Make() *models.FarmasiObat {
	idx := rng.Intn(999999)
	barcode := fmt.Sprintf("899%010d", idx)
	name := fmt.Sprintf("FarmasiObat %d", idx)
	keterangan := fmt.Sprintf("Keterangan FarmasiObat %d", idx)

	createdBy := int64(rng.Intn(99) + 1)
	updatedBy := int64(rng.Intn(99) + 1)

	item := &models.FarmasiObat{
		Code:          nil,
		KFCode:        nil,
		FHIRCode:      nil,
		BPJSCode:      nil,
		Barcode:       &barcode,
		Name:          name,
		Keterangan:    &keterangan,
		Psikotropika:  false,
		SupportBPJS:   false,
		SatuanBesarID: 1,
		SatuanKecilID: 1,
		Pack:          100.0,
		JenisID:       1,
		GolonganID:    1,
		Margin:        20.0,
		MarginKhusus:  nil,
		IsAktif:       true,
		CreatedBy:     &createdBy,
		UpdatedBy:     &updatedBy,
	}

	setNullableString := func(key string, target **string) {
		if v, ok := f.overrides[key]; ok {
			if v == nil {
				*target = nil
			} else {
				s := v.(string)
				*target = &s
			}
		}
	}

	setNullableString("code", &item.Code)
	setNullableString("kfa_code", &item.KFCode)
	setNullableString("fhir_code", &item.FHIRCode)
	setNullableString("bpjs_code", &item.BPJSCode)
	setNullableString("barcode", &item.Barcode)
	setNullableString("keterangan", &item.Keterangan)
	setNullableString("alasan_menghapus", &item.AlasanMenghapus)

	if v, ok := f.overrides["name"]; ok {
		item.Name = v.(string)
	}
	if v, ok := f.overrides["psikotropika"]; ok {
		item.Psikotropika = v.(bool)
	}
	if v, ok := f.overrides["support_bpjs"]; ok {
		item.SupportBPJS = v.(bool)
	}
	if v, ok := f.overrides["satuan_besar_id"]; ok {
		item.SatuanBesarID = v.(int64)
	}
	if v, ok := f.overrides["satuan_kecil_id"]; ok {
		item.SatuanKecilID = v.(int64)
	}
	if v, ok := f.overrides["pack"]; ok {
		item.Pack = v.(float64)
	}
	if v, ok := f.overrides["jenis_id"]; ok {
		item.JenisID = v.(int64)
	}
	if v, ok := f.overrides["golongan_id"]; ok {
		item.GolonganID = v.(int64)
	}
	if v, ok := f.overrides["kategoris"]; ok {
		item.Kategoris = v.([]models.ObatKategori)
	}
	if v, ok := f.overrides["margin"]; ok {
		item.Margin = v.(float64)
	}
	if v, ok := f.overrides["is_aktif"]; ok {
		item.IsAktif = v.(bool)
	}
	if v, ok := f.overrides["created_by"]; ok {
		if v == nil {
			item.CreatedBy = nil
		} else {
			id := v.(int64)
			item.CreatedBy = &id
		}
	}
	if v, ok := f.overrides["updated_by"]; ok {
		if v == nil {
			item.UpdatedBy = nil
		} else {
			id := v.(int64)
			item.UpdatedBy = &id
		}
	}

	return item
}

func (f *FarmasiObatFactory) MakeMany(count int) []*models.FarmasiObat {
	items := make([]*models.FarmasiObat, count)
	for i := 0; i < count; i++ {
		items[i] = f.Make()
	}
	return items
}
