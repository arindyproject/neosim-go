package auth

import (
	"database/sql"

	"neosim_go/config"

	"neosim_go/internal/apps"
	"neosim_go/internal/modules/auth/models"
	rbacContracts "neosim_go/internal/modules/rbac/contracts"       // ← Tambahkan import contract RBAC
	rbacRepositories "neosim_go/internal/modules/rbac/repositories" // ← Tambahkan import repository RBAC

	menuContracts "neosim_go/internal/modules/menu/menu/contracts"
	menuRepositories "neosim_go/internal/modules/menu/menu/repositories"

	"github.com/labstack/echo/v5"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type registryModule struct {
	db       *gorm.DB
	redis    *redis.Client
	cfg      *config.Config
	rbacRepo rbacContracts.RBACRepository // ← Tambahkan field rbacRepo di struct registry
	menuRepo menuContracts.MenuRepository // ← Tambahkan field menuRepo di struct registry
}

func init() {
	apps.Register(&registryModule{})
}

// ─── Injections ────────────────────────────────────────────────────────────────

func (r *registryModule) SetDB(db *gorm.DB) {
	r.db = db
	// SOLUSI: Inisialisasi rbacRepo di sini agar tidak nil saat aplikasi dijalankan
	r.rbacRepo = rbacRepositories.NewRBACRepository(db)
	r.menuRepo = menuRepositories.NewMenuRepository(db)
	println("auth.SetDB: menuRepo nil?", r.menuRepo == nil)
	println("auth.SetDB: rbacRepo nil?", r.rbacRepo == nil)
}

func (r *registryModule) SetRedis(client *redis.Client) {
	r.redis = client
}

func (r *registryModule) SetConfig(cfg *config.Config) {
	r.cfg = cfg
}

// ─── Routes ────────────────────────────────────────────────────────────────────

func (r *registryModule) InitRoutes(e *echo.Echo) {
	// SOLUSI: Sisipkan rbacRepo dan menuRepo sebagai parameter ke-3 dan ke-4 sesuai perubahan pada fungsi NewModule sebelumnya
	println("auth.InitRoutes: menuRepo nil?", r.menuRepo == nil) // ← TAMBAH
	NewModule(r.db, r.redis, r.rbacRepo, r.menuRepo, r.cfg).InitRoutes(e)
}

// ─── Migration ─────────────────────────────────────────────────────────────────

func (r *registryModule) Models() []interface{} {
	return []interface{}{
		&models.AuthToken{},
		&models.LoginHistory{},
		&models.PasswordHistory{},
	}
}

func (r *registryModule) SeedData(db *gorm.DB) error {
	return nil
}

func (r *registryModule) MigrateSQL(sqlDB *sql.DB) error {
	return nil // Gunakan GORM auto-migrate
}
