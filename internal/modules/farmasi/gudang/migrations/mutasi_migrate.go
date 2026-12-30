package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152708_create_farmasi_gudang_mutasis_table.sql
var mutasiSQL string

// MigrateMutasi menjalankan GORM auto-migration
func MigrateMutasi(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Mutasi{})
}

// MigrateMutasiWithSQL menjalankan migrasi via raw SQL
func MigrateMutasiWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(mutasiSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_mutasis table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_mutasis table migrated successfully")
	return nil
}

// DropMutasiTable menghapus tabel (gunakan dengan hati-hati!)
func DropMutasiTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Mutasi{})
}
