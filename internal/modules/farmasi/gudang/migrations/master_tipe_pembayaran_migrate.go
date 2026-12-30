package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152647_create_farmasi_gudang_master_tipe_pembayarans_table.sql
var master_tipe_pembayaranSQL string

// MigrateMasterTipePembayaran menjalankan GORM auto-migration
func MigrateMasterTipePembayaran(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.MasterTipePembayaran{})
}

// MigrateMasterTipePembayaranWithSQL menjalankan migrasi via raw SQL
func MigrateMasterTipePembayaranWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(master_tipe_pembayaranSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_master_tipe_pembayarans table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_master_tipe_pembayarans table migrated successfully")
	return nil
}

// DropMasterTipePembayaranTable menghapus tabel (gunakan dengan hati-hati!)
func DropMasterTipePembayaranTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.MasterTipePembayaran{})
}
