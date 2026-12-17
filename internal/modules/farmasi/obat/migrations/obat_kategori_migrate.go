package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261217140329_create_farmasi_obat_obat_kategoris_table.sql
var obat_kategoriSQL string

// MigrateObatKategori menjalankan GORM auto-migration
func MigrateObatKategori(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatKategori{})
}

// MigrateObatKategoriWithSQL menjalankan migrasi via raw SQL
func MigrateObatKategoriWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_kategoriSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_kategoris table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_kategoris table migrated successfully")
	return nil
}

// DropObatKategoriTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatKategoriTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatKategori{})
}
