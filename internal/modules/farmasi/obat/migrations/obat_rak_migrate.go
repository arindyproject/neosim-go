package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261228114328_create_farmasi_obat_obat_raks_table.sql
var obat_rakSQL string

// MigrateObatRak menjalankan GORM auto-migration
func MigrateObatRak(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatRak{})
}

// MigrateObatRakWithSQL menjalankan migrasi via raw SQL
func MigrateObatRakWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_rakSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_raks table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_raks table migrated successfully")
	return nil
}

// DropObatRakTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatRakTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatRak{})
}
