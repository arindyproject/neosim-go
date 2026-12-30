package migrations

import (
	"database/sql"
	_ "embed"
	"log"

	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
)

//go:embed 20261230152604_create_farmasi_gudang_members_table.sql
var memberSQL string

// MigrateMember menjalankan GORM auto-migration
func MigrateMember(db *gorm.DB) error {
	return db.Migrator().CreateTable(&models.Member{})
}

// MigrateMemberWithSQL menjalankan migrasi via raw SQL
func MigrateMemberWithSQL(sqlDB *sql.DB) error {
	_, err := sqlDB.Exec(memberSQL)
	if err != nil {
		log.Printf("Error creating farmasi_gudang_members table: %v", err)
		return err
	}
	log.Println("farmasi_gudang_members table migrated successfully")
	return nil
}

// DropMemberTable menghapus tabel (gunakan dengan hati-hati!)
func DropMemberTable(db *gorm.DB) error {
	return db.Migrator().DropTable(&models.Member{})
}
