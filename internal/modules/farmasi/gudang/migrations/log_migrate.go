package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261231083924_create_farmasi_gudang_logs_table.sql
var logSQL string

// MigrateLog menjalankan GORM auto-migration
func MigrateLog(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Log{})
}

// MigrateLogWithSQL menjalankan migrasi via raw SQL
func MigrateLogWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(logSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_logs table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_logs table migrated successfully")
	return nil
}

// DropLogTable menghapus tabel (gunakan dengan hati-hati!)
func DropLogTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Log{})
}
