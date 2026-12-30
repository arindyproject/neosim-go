package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152652_create_farmasi_gudang_surat_pesanans_table.sql
var surat_pesananSQL string

// MigrateSuratPesanan menjalankan GORM auto-migration
func MigrateSuratPesanan(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.SuratPesanan{})
}

// MigrateSuratPesananWithSQL menjalankan migrasi via raw SQL
func MigrateSuratPesananWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(surat_pesananSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_surat_pesanans table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_surat_pesanans table migrated successfully")
	return nil
}

// DropSuratPesananTable menghapus tabel (gunakan dengan hati-hati!)
func DropSuratPesananTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.SuratPesanan{})
}
