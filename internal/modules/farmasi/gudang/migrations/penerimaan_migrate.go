package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231083946_create_farmasi_gudang_penerimaans_table.sql
var penerimaanSQL string

// MigratePenerimaan menjalankan GORM auto-migration
func MigratePenerimaan(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Penerimaan{})
}

// MigratePenerimaanWithSQL menjalankan migrasi via raw SQL
func MigratePenerimaanWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(penerimaanSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_penerimaans table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_penerimaans table migrated successfully")
	return nil
}

// DropPenerimaanTable menghapus tabel (gunakan dengan hati-hati!)
func DropPenerimaanTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Penerimaan{})
}
