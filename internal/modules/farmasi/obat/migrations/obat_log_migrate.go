package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
)

//go:embed 20261228114353_create_farmasi_obat_obat_logs_table.sql
var obat_logSQL string

// MigrateObatLog menjalankan GORM auto-migration
func MigrateObatLog(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.ObatLog{})
}

// MigrateObatLogWithSQL menjalankan migrasi via raw SQL
func MigrateObatLogWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(obat_logSQL)
	if err != nil {
		log.Printf("Error creating farmasi_obat_obat_logs table: %v", err)
		return err
	}
	log.Println("farmasi_obat_obat_logs table migrated successfully")
	return nil
}

// DropObatLogTable menghapus tabel (gunakan dengan hati-hati!)
func DropObatLogTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.ObatLog{})
}
