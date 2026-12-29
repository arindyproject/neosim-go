package obat

import (
	"database/sql"
	"log"

	"neosim_go/config"
	"neosim_go/internal/apps"
	"neosim_go/internal/modules/farmasi/obat/migrations"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/shared/cache"
	"neosim_go/internal/shared/utils"

	authContracts "neosim_go/internal/modules/auth/contracts"
	authRepositories "neosim_go/internal/modules/auth/repositories"
	rbacContracts "neosim_go/internal/modules/rbac/contracts"
	rbacRepositories "neosim_go/internal/modules/rbac/repositories"
	userRepositories "neosim_go/internal/modules/users/repositories"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

type registryModule struct {
	db           *gorm.DB
	cfg          *config.Config
	rbacRepo     rbacContracts.RBACRepository
	authRepo     authContracts.AuthRepository
	cacheManager *cache.Manager //CACHE
}

func init() {
	apps.Register(&registryModule{})
}

func (r *registryModule) SetDB(db *gorm.DB) {
	r.db = db
	r.rbacRepo = rbacRepositories.NewRBACRepository(db)
	r.authRepo = authRepositories.NewAuthRepository(db)
}

func (r *registryModule) SetConfig(cfg *config.Config) {
	r.cfg = cfg

	// ─── Inisialisasi Cache Manager ─────────────────────────────────────────
	if cfg.CacheMasterGeneral {
		client, err := cfg.ConnectRedis()
		if err != nil {
			log.Printf("⚠️ Warning: Gagal koneksi ke Redis untuk cache FarmasiObatAtribut: %v", err)
			r.cacheManager = cache.NewManager(nil, false, 0)
		} else {
			r.cacheManager = cache.NewManager(client, true, cfg.CacheMasterGeneralTTLDay)
			log.Println("✅ Cache Manager untukFarmasiObatAtribut berhasil diinisialisasi")
		}
	} else {
		r.cacheManager = cache.NewManager(nil, false, 0)
	}
}

func (r *registryModule) InitRoutes(e *echo.Echo) {
	jwtManager := utils.NewJWTManager(
		r.cfg.JWTSecret,
		r.cfg.JWTIssuer,
		r.cfg.JWTAccessTokenExpMinutes,
		r.cfg.JWTRefreshTokenExpDays,
	)
	userRepo := userRepositories.NewRepository(r.db)

	NewModule(r.db, jwtManager, r.rbacRepo, r.authRepo, userRepo, r.cfg, r.cacheManager).InitRoutes(e)
}
func (r *registryModule) Models() []interface{} {
	return []interface{}{
		&models.ObatRak{},
		&models.ObatJenis{},
		&models.ObatKategori{},
		&models.ObatSatuan{},
		&models.ObatGolongan{},
		&models.FarmasiObat{},
		&models.ObatLog{},
		// GEN:ITEM_MODELS
	}
}

func (r *registryModule) SeedData(db *gorm.DB) error {
	return nil
}

func (r *registryModule) MigrateSQL(sqlDB *sql.DB) error {
	// 1. Tabel master / referensi terlebih dahulu
	if err := migrations.MigrateObatJenisWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateObatKategoriWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateObatSatuanWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateObatGolonganWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateObatRakWithSQL(sqlDB); err != nil {
		return err
	}

	// 2. Tabel utama setelah referensi siap
	if err := migrations.MigrateFarmasiObatWithSQL(sqlDB); err != nil {
		return err
	}

	// 3. Log / audit trail paling akhir
	if err := migrations.MigrateObatLogWithSQL(sqlDB); err != nil {
		return err
	}
	// GEN:ITEM_MIGRATIONS
	return nil
}
