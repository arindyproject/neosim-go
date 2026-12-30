package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152658_create_farmasi_gudang_stoks_table.sql
var stokSQL string

// MigrateStok menjalankan GORM auto-migration
func MigrateStok(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Stok{})
}

// MigrateStokWithSQL menjalankan migrasi via raw SQL
func MigrateStokWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(stokSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_stoks table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_stoks table migrated successfully")
	return nil
}

// DropStokTable menghapus tabel (gunakan dengan hati-hati!)
func DropStokTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Stok{})
}
