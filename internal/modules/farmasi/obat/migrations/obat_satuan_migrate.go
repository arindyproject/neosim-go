package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261217140334_create_farmasi_obat_obat_satuans_table.sql
var obat_satuanSQL string

// MigrateObatSatuan menjalankan GORM auto-migration
func MigrateObatSatuan(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatSatuan{})
}

// MigrateObatSatuanWithSQL menjalankan migrasi via raw SQL
func MigrateObatSatuanWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_satuanSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_satuans table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_satuans table migrated successfully")
	return nil
}

// DropObatSatuanTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatSatuanTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatSatuan{})
}
