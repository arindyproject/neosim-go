package models

import (
	"time"

	"gorm.io/gorm"
)

// FarmasiObat represents the farmasi_obats table in database
type FarmasiObat struct {
	ID int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`

	Code     *string `gorm:"column:code;type:varchar(64)" json:"code,omitempty"`
	KFCode   *string `gorm:"column:kfa_code;type:varchar(64)" json:"kfa_code,omitempty"`
	FHIRCode *string `gorm:"column:fhir_code;type:varchar(64)" json:"fhir_code,omitempty"`
	BPJSCode *string `gorm:"column:bpjs_code;type:varchar(64)" json:"bpjs_code,omitempty"`
	Barcode  *string `gorm:"column:barcode;type:varchar(64)" json:"barcode,omitempty"`

	Name         string  `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Keterangan   *string `gorm:"column:keterangan;type:text" json:"keterangan,omitempty"`
	Psikotropika bool    `gorm:"column:psikotropika;not null;default:false" json:"psikotropika"`
	SupportBPJS  bool    `gorm:"column:support_bpjs;not null;default:false" json:"support_bpjs"`

	SatuanBesarID int64   `gorm:"column:satuan_besar_id;not null" json:"satuan_besar_id"`
	SatuanKecilID int64   `gorm:"column:satuan_kecil_id;not null" json:"satuan_kecil_id"`
	Pack          float64 `gorm:"column:pack;type:numeric(12,2);not null;default:0" json:"pack"`

	JenisID    int64 `gorm:"column:jenis_id;not null" json:"jenis_id"`
	GolonganID int64 `gorm:"column:golongan_id;not null" json:"golongan_id"`
	IsAktif    bool  `gorm:"column:is_aktif;not null;default:true" json:"is_aktif"`
	IsKronis   bool  `gorm:"column:is_kronis;not null;default:false" json:"is_kronis"`
	IsPRB      bool  `gorm:"column:is_prb;not null;default:false" json:"is_prb"`
	IsKemo     bool  `gorm:"column:is_kemo;not null;default:false" json:"is_kemo"`

	Margin       float64  `gorm:"column:margin;type:numeric(5,2);not null;default:20.00" json:"margin"`
	MarginKhusus *float64 `gorm:"column:margin_khusus;type:numeric(5,2)" json:"margin_khusus,omitempty"`

	// Relasi referensi (gunakan Preload sesuai kebutuhan endpoint)
	SatuanBesar *ObatSatuan   `gorm:"foreignKey:SatuanBesarID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"satuan_besar,omitempty"`
	SatuanKecil *ObatSatuan   `gorm:"foreignKey:SatuanKecilID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"satuan_kecil,omitempty"`
	Jenis       *ObatJenis    `gorm:"foreignKey:JenisID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"jenis,omitempty"`
	Golongan    *ObatGolongan `gorm:"foreignKey:GolonganID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"golongan,omitempty"`

	// Many-to-many kategori
	Kategoris []ObatKategori `gorm:"many2many:farmasi_obat_obat_kategori_pivots;joinForeignKey:FarmasiObatID;joinReferences:ObatKategoriID" json:"kategoris,omitempty"`

	// Audit log dipisah (hindari preload default di list)
	Logs []ObatLog `gorm:"foreignKey:ObatID;references:ID" json:"logs,omitempty"`

	AlasanMenghapus *string        `gorm:"column:alasan_menghapus;type:text" json:"alasan_menghapus,omitempty"`
	CreatedBy       *int64         `gorm:"column:created_by" json:"created_by"`
	UpdatedBy       *int64         `gorm:"column:updated_by" json:"updated_by"`
	DeletedBy       *int64         `gorm:"column:deleted_by" json:"deleted_by"`
	CreatedAt       time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:NOW()" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
}

func (FarmasiObat) TableName() string {
	return "farmasi_obats"
}
