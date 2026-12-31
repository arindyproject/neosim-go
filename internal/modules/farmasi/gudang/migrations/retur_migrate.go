package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231083957_create_farmasi_gudang_returs_table.sql
var returSQL string

// MigrateRetur menjalankan GORM auto-migration
func MigrateRetur(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Retur{})
}

// MigrateReturWithSQL menjalankan migrasi via raw SQL
func MigrateReturWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(returSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_returs table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_returs table migrated successfully")
	return nil
}

// DropReturTable menghapus tabel (gunakan dengan hati-hati!)
func DropReturTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Retur{})
}
