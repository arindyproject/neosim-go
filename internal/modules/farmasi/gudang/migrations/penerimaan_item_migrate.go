package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152703_create_farmasi_gudang_penerimaan_items_table.sql
var penerimaan_itemSQL string

// MigratePenerimaanItem menjalankan GORM auto-migration
func MigratePenerimaanItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.PenerimaanItem{})
}

// MigratePenerimaanItemWithSQL menjalankan migrasi via raw SQL
func MigratePenerimaanItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(penerimaan_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_penerimaan_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_penerimaan_items table migrated successfully")
	return nil
}

// DropPenerimaanItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropPenerimaanItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.PenerimaanItem{})
}
