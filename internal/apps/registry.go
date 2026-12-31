package apps

import (
	"database/sql"
	"log"

	"neosim_go/config"

	"github.com/labstack/echo/v5"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ─── Interfaces ────────────────────────────────────────────────────────────────

type Module interface {
	Models() []interface{}
	SeedData(db *gorm.DB) error
	MigrateSQL(sqlDB *sql.DB) error
	InitRoutes(e *echo.Echo)
}

type DBInjectable interface {
	SetDB(db *gorm.DB)
}

type RedisInjectable interface {
	SetRedis(client *redis.Client)
}

type ConfigInjectable interface {
	SetConfig(cfg *config.Config)
}

// ─── Registry ──────────────────────────────────────────────────────────────────

var registeredModules []Module

func Register(m Module) {
	registeredModules = append(registeredModules, m)
}

// ─── Routes ────────────────────────────────────────────────────────────────────

func InitAllRoutes(e *echo.Echo) {
	for _, m := range registeredModules {
		m.InitRoutes(e)
	}
}

// ─── Injections ────────────────────────────────────────────────────────────────

func InjectDB(db *gorm.DB) {
	for _, m := range registeredModules {
		if injectable, ok := m.(DBInjectable); ok {
			injectable.SetDB(db)
		}
	}
}

func InjectRedis(client *redis.Client) {
	for _, m := range registeredModules {
		if injectable, ok := m.(RedisInjectable); ok {
			injectable.SetRedis(client)
		}
	}
}

func InjectConfig(cfg *config.Config) {
	for _, m := range registeredModules {
		if injectable, ok := m.(ConfigInjectable); ok {
			injectable.SetConfig(cfg)
		}
	}
}

// ─── Migration ─────────────────────────────────────────────────────────────────

func AllModels() []interface{} {
	var all []interface{}
	for _, m := range registeredModules {
		all = append(all, m.Models()...)
	}
	return all
}

//func DropAll(db *gorm.DB) error {
//	models := AllModels()
//	reversed := make([]interface{}, len(models))
//	for i, m := range models {
//		reversed[len(models)-1-i] = m
//	}
//	return db.Migrator().DropTable(reversed...)
//}

func DropAll(db *gorm.DB) error {
	models := AllModels()

	var joinTables []interface{}
	reversed := make([]interface{}, len(models))

	for i, m := range models {
		reversed[len(models)-1-i] = m

		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(m); err != nil {
			return err
		}
		for _, rel := range stmt.Schema.Relationships.Many2Many {
			joinTables = append(joinTables, rel.JoinTable.Table)
		}
	}

	// Pivot di-drop lebih dulu, baru tabel induknya
	return db.Migrator().DropTable(append(joinTables, reversed...)...)
}

func MigrateAll(db *gorm.DB) error {
	for _, m := range registeredModules {
		if err := db.AutoMigrate(m.Models()...); err != nil {
			return err
		}
	}
	return nil
}

func SeedAll(db *gorm.DB) {
	// Warn: query biasa disembunyikan, error dan query lambat tetap tampil
	quiet := db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Warn)})

	for _, m := range registeredModules {
		if err := m.SeedData(quiet); err != nil {
			log.Printf("⚠️  seed %T gagal: %v", m, err)
		}
	}
}

func MigrateAllSQL(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	for _, m := range registeredModules {
		if err := m.MigrateSQL(sqlDB); err != nil {
			return err
		}
	}
	return nil
}
