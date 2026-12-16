package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261216114754_create_farmasi_obat_obat_jeniss_table.sql
var obat_jenisSQL string

// MigrateObatJenis menjalankan GORM auto-migration
func MigrateObatJenis(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatJenis{})
}

// MigrateObatJenisWithSQL menjalankan migrasi via raw SQL
func MigrateObatJenisWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_jenisSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_jeniss table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_jeniss table migrated successfully")
	return nil
}

// DropObatJenisTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatJenisTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatJenis{})
}
