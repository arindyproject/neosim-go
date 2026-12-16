package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/farmasi/models"

	"gorm.io/gorm"
)

//go:embed 001_create_farmasis_table.sql
var farmasiSQL string

// MigrateFarmasi menjalankan GORM auto-migration
func MigrateFarmasi(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Farmasi{})
}

// MigrateFarmasiWithSQL menjalankan migrasi via raw SQL
func MigrateFarmasiWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(farmasiSQL)
	if err != nil {
		log.Printf("Error creating farmasis table: %v", err)
		return err
	}
	log.Println("farmasis table migrated successfully")
	return nil
}

// DropFarmasiTable menghapus tabel (gunakan dengan hati-hati!)
func DropFarmasiTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Farmasi{})
}
