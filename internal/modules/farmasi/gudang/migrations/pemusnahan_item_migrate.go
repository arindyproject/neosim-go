package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231113406_create_farmasi_gudang_pemusnahan_items_table.sql
var pemusnahan_itemSQL string

// MigratePemusnahanItem menjalankan GORM auto-migration
func MigratePemusnahanItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.PemusnahanItem{})
}

// MigratePemusnahanItemWithSQL menjalankan migrasi via raw SQL
func MigratePemusnahanItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(pemusnahan_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_pemusnahan_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_pemusnahan_items table migrated successfully")
	return nil
}

// DropPemusnahanItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropPemusnahanItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.PemusnahanItem{})
}
