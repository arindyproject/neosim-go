package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152714_create_farmasi_gudang_retur_items_table.sql
var retur_itemSQL string

// MigrateReturItem menjalankan GORM auto-migration
func MigrateReturItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ReturItem{})
}

// MigrateReturItemWithSQL menjalankan migrasi via raw SQL
func MigrateReturItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(retur_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_retur_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_retur_items table migrated successfully")
	return nil
}

// DropReturItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropReturItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ReturItem{})
}
