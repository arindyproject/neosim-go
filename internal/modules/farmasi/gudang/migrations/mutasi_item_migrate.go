package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231083952_create_farmasi_gudang_mutasi_items_table.sql
var mutasi_itemSQL string

// MigrateMutasiItem menjalankan GORM auto-migration
func MigrateMutasiItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.MutasiItem{})
}

// MigrateMutasiItemWithSQL menjalankan migrasi via raw SQL
func MigrateMutasiItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(mutasi_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_mutasi_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_mutasi_items table migrated successfully")
	return nil
}

// DropMutasiItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropMutasiItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.MutasiItem{})
}
