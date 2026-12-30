package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 001_create_farmasi_gudangs_table.sql
var gudangSQL string

// MigrateFarmasiGudang menjalankan GORM auto-migration
func MigrateFarmasiGudang(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.FarmasiGudang{})
}

// MigrateFarmasiGudangWithSQL menjalankan migrasi via raw SQL
func MigrateFarmasiGudangWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(gudangSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudangs table: %v", err)
		return err
	}
	log.Println("farmasi_gudangs table migrated successfully")
	return nil
}

// DropFarmasiGudangTable menghapus tabel (gunakan dengan hati-hati!)
func DropFarmasiGudangTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.FarmasiGudang{})
}
