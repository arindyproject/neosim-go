package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152652_create_farmasi_gudang_surat_pesanan_items_table.sql
var surat_pesanan_itemSQL string

// MigrateSuratPesananItem menjalankan GORM auto-migration
func MigrateSuratPesananItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.SuratPesananItem{})
}

// MigrateSuratPesananItemWithSQL menjalankan migrasi via raw SQL
func MigrateSuratPesananItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(surat_pesanan_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_surat_pesanan_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_surat_pesanan_items table migrated successfully")
	return nil
}

// DropSuratPesananItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropSuratPesananItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.SuratPesananItem{})
}
