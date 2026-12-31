package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231113406_create_farmasi_gudang_pemusnahans_table.sql
var pemusnahanSQL string

// MigratePemusnahan menjalankan GORM auto-migration
func MigratePemusnahan(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Pemusnahan{})
}

// MigratePemusnahanWithSQL menjalankan migrasi via raw SQL
func MigratePemusnahanWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(pemusnahanSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_pemusnahans table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_pemusnahans table migrated successfully")
	return nil
}

// DropPemusnahanTable menghapus tabel (gunakan dengan hati-hati!)
func DropPemusnahanTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Pemusnahan{})
}
