package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 001_create_farmasi_obats_table.sql
var obatSQL string

// MigrateFarmasiObat menjalankan GORM auto-migration (aman untuk idempotensi)
func MigrateFarmasiObat(db *gorm.DB) error {
	return db.Migrator().AutoMigrate(&models.FarmasiObat{})
}

// MigrateFarmasiObatWithSQL menjalankan migrasi via raw SQL
func MigrateFarmasiObatWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obatSQL)
	if err != nil {
		log.Printf("Error migrating farmasi_obats table: %v", err)
		return err
	}
	log.Println("farmasi_obats table migrated successfully")
	return nil
}

// DropFarmasiObatTable menghapus tabel (gunakan dengan hati-hati!)
func DropFarmasiObatTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.FarmasiObat{})
}
