package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ObatLog represents the farmasi_obat_obat_logs table in database
type ObatLog struct {
	ID int64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`

	ObatID     int64          `gorm:"column:obat_id;not null;index:idx_obat_logs,priority:1" json:"obat_id"`
	Aksi       string         `gorm:"column:aksi;type:varchar(10);not null" json:"aksi"`
	Changes    datatypes.JSON `gorm:"column:changes;type:jsonb;not null" json:"changes"`
	Keterangan *string        `gorm:"column:keterangan;type:text" json:"keterangan"`

	CreatedBy *int64         `gorm:"column:created_by" json:"created_by"`
	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
}

func (ObatLog) TableName() string {
	return "farmasi_obat_obat_logs"
}
