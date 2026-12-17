package models

import (
	"time"

	"gorm.io/gorm"
)

// ObatJenis represents the farmasi_obat_obat_jeniss table in database
type ObatJenis struct {
	ID       int64   `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Code     string  `gorm:"column:code;type:varchar(100);not null;unique" json:"code"`
	Label    string  `gorm:"column:label;type:varchar(255);not null;unique" json:"label"`
	FHIRCode *string `gorm:"column:fhir_code;type:text" json:"fhir_code"`

	CreatedBy *int64         `gorm:"column:created_by" json:"created_by"`
	UpdatedBy *int64         `gorm:"column:updated_by" json:"updated_by"`
	DeletedBy *int64         `gorm:"column:deleted_by" json:"deleted_by"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:NOW()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
}

func (ObatJenis) TableName() string {
	return "farmasi_obat_jeniss"
}
