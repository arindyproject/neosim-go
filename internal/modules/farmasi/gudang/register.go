package gudang

import (
	"database/sql"
	"log"

	"neosim_go/config"
	"neosim_go/internal/apps"
	"neosim_go/internal/modules/farmasi/gudang/migrations"
	"neosim_go/internal/modules/farmasi/gudang/models"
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
			log.Printf("⚠️ Warning: Gagal koneksi ke Redis untuk cache Farmasi Gudang: %v", err)
			r.cacheManager = cache.NewManager(nil, false, 0)
		} else {
			r.cacheManager = cache.NewManager(client, true, cfg.CacheMasterGeneralTTLDay)
			log.Println("✅ Cache Manager untuk Farmasi Gudang berhasil diinisialisasi")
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
		&models.FarmasiGudang{},
		&models.Log{},
		&models.Member{},
		&models.Rak{},
		&models.MasterSupplier{},
		&models.MasterTipePembayaran{},
		&models.MasterSumberDana{},
		&models.SuratPesanan{},
		&models.SuratPesananItem{},
		&models.Stok{},
		&models.StokKartu{},
		&models.Penerimaan{},
		&models.PenerimaanItem{},
		&models.Mutasi{},
		&models.MutasiItem{},
		&models.Retur{},
		&models.ReturItem{},
		&models.StokOpname{},
		&models.StokOpnameItem{},
		&models.Pemusnahan{},
		&models.PemusnahanItem{},
		// GEN:ITEM_MODELS
	}
}

func (r *registryModule) SeedData(db *gorm.DB) error {
	return nil
}

func (r *registryModule) MigrateSQL(sqlDB *sql.DB) error {
	if err := migrations.MigrateFarmasiGudangWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateLogWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMemberWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateRakWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMasterSupplierWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMasterTipePembayaranWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMasterSumberDanaWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateSuratPesananWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateSuratPesananItemWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateStokWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateStokKartuWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigratePenerimaanWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigratePenerimaanItemWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMutasiWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateMutasiItemWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateReturWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateReturItemWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateStokOpnameWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigrateStokOpnameItemWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigratePemusnahanWithSQL(sqlDB); err != nil {
		return err
	}
	if err := migrations.MigratePemusnahanItemWithSQL(sqlDB); err != nil {
		return err
	}
	// GEN:ITEM_MIGRATIONS
	return nil
}
