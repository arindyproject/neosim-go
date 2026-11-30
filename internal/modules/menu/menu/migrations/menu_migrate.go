package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/menu/menu/models"

	"gorm.io/gorm"
)

//go:embed 001_create_menus_table.sql
var menuSQL string

// MigrateMenu menjalankan GORM auto-migration
func MigrateMenu(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Menu{})
}

// MigrateMenuWithSQL menjalankan migrasi via raw SQL
func MigrateMenuWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(menuSQL)
	if err != nil {
		log.Printf("Error creating menus table: %v", err)
		return err
	}
	log.Println("menus table migrated successfully")
	return nil
}

// DropMenuTable menghapus tabel (gunakan dengan hati-hati!)
func DropMenuTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Menu{})
}
