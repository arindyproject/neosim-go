package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231084001_create_farmasi_gudang_stok_opnames_table.sql
var stok_opnameSQL string

// MigrateStokOpname menjalankan GORM auto-migration
func MigrateStokOpname(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.StokOpname{})
}

// MigrateStokOpnameWithSQL menjalankan migrasi via raw SQL
func MigrateStokOpnameWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(stok_opnameSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_stok_opnames table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_stok_opnames table migrated successfully")
	return nil
}

// DropStokOpnameTable menghapus tabel (gunakan dengan hati-hati!)
func DropStokOpnameTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.StokOpname{})
}
