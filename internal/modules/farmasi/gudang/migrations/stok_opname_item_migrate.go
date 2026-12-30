package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152719_create_farmasi_gudang_stok_opname_items_table.sql
var stok_opname_itemSQL string

// MigrateStokOpnameItem menjalankan GORM auto-migration
func MigrateStokOpnameItem(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.StokOpnameItem{})
}

// MigrateStokOpnameItemWithSQL menjalankan migrasi via raw SQL
func MigrateStokOpnameItemWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(stok_opname_itemSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_stok_opname_items table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_stok_opname_items table migrated successfully")
	return nil
}

// DropStokOpnameItemTable menghapus tabel (gunakan dengan hati-hati!)
func DropStokOpnameItemTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.StokOpnameItem{})
}
