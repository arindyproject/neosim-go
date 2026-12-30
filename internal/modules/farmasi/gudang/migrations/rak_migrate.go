package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152604_create_farmasi_gudang_raks_table.sql
var rakSQL string

// MigrateRak menjalankan GORM auto-migration
func MigrateRak(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Rak{})
}

// MigrateRakWithSQL menjalankan migrasi via raw SQL
func MigrateRakWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(rakSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_raks table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_raks table migrated successfully")
	return nil
}

// DropRakTable menghapus tabel (gunakan dengan hati-hati!)
func DropRakTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Rak{})
}
