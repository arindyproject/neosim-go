package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152658_create_farmasi_gudang_stok_kartus_table.sql
var stok_kartuSQL string

// MigrateStokKartu menjalankan GORM auto-migration
func MigrateStokKartu(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.StokKartu{})
}

// MigrateStokKartuWithSQL menjalankan migrasi via raw SQL
func MigrateStokKartuWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(stok_kartuSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_stok_kartus table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_stok_kartus table migrated successfully")
	return nil
}

// DropStokKartuTable menghapus tabel (gunakan dengan hati-hati!)
func DropStokKartuTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.StokKartu{})
}
