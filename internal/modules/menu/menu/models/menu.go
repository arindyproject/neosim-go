package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// JSONSlice adalah tipe helper untuk kolom JSON yang berisi array (roles, permissions)
type JSONSlice []string

// Value implements driver.Valuer agar bisa disimpan ke kolom json
func (j JSONSlice) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner agar bisa dibaca dari kolom json
func (j *JSONSlice) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

// Menu represents the menus table in database
type Menu struct {
	ID          int64          `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Name        string         `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Link        *string        `gorm:"column:link;type:varchar(255)" json:"link"`
	Icon        *string        `gorm:"column:icon;type:varchar(255)" json:"icon"`
	Roles       JSONSlice      `gorm:"column:roles;type:json" json:"roles"`
	Permissions JSONSlice      `gorm:"column:permissions;type:json" json:"permissions"`
	ParentID    *int64         `gorm:"column:parent_id" json:"parent_id"`
	Parent      *Menu          `gorm:"foreignKey:ParentID;references:ID;constraint:OnDelete:SET NULL" json:"parent,omitempty"`
	Children    []Menu         `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Order       int            `gorm:"column:order;type:integer;not null;default:0" json:"order"`
	IsActive    bool           `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	CreatedAt   time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:NOW()" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;type:timestamptz;not null;default:NOW()" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz;index" json:"deleted_at"`
	CreatedBy   *int64         `gorm:"column:created_by" json:"created_by"`
	UpdatedBy   *int64         `gorm:"column:updated_by" json:"updated_by"`
}

func (Menu) TableName() string {
	return "menus"
}
