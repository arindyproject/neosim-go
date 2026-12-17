package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261217140339_create_farmasi_obat_obat_golongans_table.sql
var obat_golonganSQL string

// MigrateObatGolongan menjalankan GORM auto-migration
func MigrateObatGolongan(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatGolongan{})
}

// MigrateObatGolonganWithSQL menjalankan migrasi via raw SQL
func MigrateObatGolonganWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_golonganSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_golongans table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_golongans table migrated successfully")
	return nil
}

// DropObatGolonganTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatGolonganTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatGolongan{})
}
