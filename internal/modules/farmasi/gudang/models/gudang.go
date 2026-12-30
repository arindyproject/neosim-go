package models

import (
	"time"

	"gorm.io/gorm"
)

// FarmasiGudang represents the farmasi_gudangs table in database
type FarmasiGudang struct {
	ID          int64   `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Code        string  `gorm:"column:code;type:varchar(30);not null;uniqueIndex:uq_farmasi_gudangs_code,where:deleted_at IS NULL" json:"code"`
	Name        string  `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Tipe        string  `gorm:"column:tipe;type:varchar(20);not null;default:'DEPO';check:chk_farmasi_gudangs_tipe,tipe IN ('GUDANG','DEPO')" json:"tipe"`
	Description *string `gorm:"column:description;type:text" json:"description"`

	TerimaPembelian     bool    `gorm:"column:terima_pembelian;not null;default:false" json:"terima_pembelian"`
	IsAktif             *bool   `gorm:"column:is_aktif;not null;default:true" json:"is_aktif"`
	SatusehatLocationID *string `gorm:"column:satusehat_location_id;type:varchar(64)" json:"satusehat_location_id"`

	CreatedBy *int64         `gorm:"column:created_by" json:"created_by"`
	UpdatedBy *int64         `gorm:"column:updated_by" json:"updated_by"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:NOW()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"-"`
}

func (FarmasiGudang) TableName() string {
	return "farmasi_gudangs"
}
