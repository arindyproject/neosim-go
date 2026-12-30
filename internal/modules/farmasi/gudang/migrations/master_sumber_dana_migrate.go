package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152647_create_farmasi_gudang_master_sumber_danas_table.sql
var master_sumber_danaSQL string

// MigrateMasterSumberDana menjalankan GORM auto-migration
func MigrateMasterSumberDana(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.MasterSumberDana{})
}

// MigrateMasterSumberDanaWithSQL menjalankan migrasi via raw SQL
func MigrateMasterSumberDanaWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(master_sumber_danaSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_master_sumber_danas table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_master_sumber_danas table migrated successfully")
	return nil
}

// DropMasterSumberDanaTable menghapus tabel (gunakan dengan hati-hati!)
func DropMasterSumberDanaTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.MasterSumberDana{})
}
