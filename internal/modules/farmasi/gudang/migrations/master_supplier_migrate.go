package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231083930_create_farmasi_gudang_master_suppliers_table.sql
var master_supplierSQL string

// MigrateMasterSupplier menjalankan GORM auto-migration
func MigrateMasterSupplier(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.MasterSupplier{})
}

// MigrateMasterSupplierWithSQL menjalankan migrasi via raw SQL
func MigrateMasterSupplierWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(master_supplierSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_master_suppliers table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_master_suppliers table migrated successfully")
	return nil
}

// DropMasterSupplierTable menghapus tabel (gunakan dengan hati-hati!)
func DropMasterSupplierTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.MasterSupplier{})
}
