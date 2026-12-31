package main

//	@title			Neosim API V1
//	@version		1.0
//	@description	REST API untuk Neosim — sistem manajemen informasi
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	Neosim Support
//	@contact.email	support@neosim.id

//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT

//	@host		localhost:1323
//	@BasePath	/api/v1

//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@scheme						bearer
//	@bearerFormat				JWT
//	@description				Masukkan token dengan format: Bearer {token}
import (
	"log"

	"net/http"

	"neosim_go/config"
	"neosim_go/internal/apps"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	appErrors "neosim_go/internal/shared/errors"
	"neosim_go/internal/shared/logger"
	"neosim_go/internal/shared/utils"

	// Import docs yang di-generate swag
	_ "neosim_go/docs"

	authMiddlewares "neosim_go/internal/modules/auth/middlewares"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	// =============== Modules ===============
	// input module baru di sini saat ada, misal:
	_ "neosim_go/internal/modules/auth"
	_ "neosim_go/internal/modules/rbac"
	_ "neosim_go/internal/modules/users"

	// Master----------------------------------
	//-------Alamat----------------------------
	_ "neosim_go/internal/modules/master/alamat"
	_ "neosim_go/internal/modules/master/departemen"
	_ "neosim_go/internal/modules/master/master"

	// Kepegawaian
	_ "neosim_go/internal/modules/kepegawaian/alamat"
	_ "neosim_go/internal/modules/kepegawaian/identifier"
	_ "neosim_go/internal/modules/kepegawaian/jabatan"
	_ "neosim_go/internal/modules/kepegawaian/kontak"
	_ "neosim_go/internal/modules/kepegawaian/kualifikasi"
	_ "neosim_go/internal/modules/kepegawaian/pegawai"
	_ "neosim_go/internal/modules/kepegawaian/pendidikan"

	// Menu
	_ "neosim_go/internal/modules/menu/menu"

	// Farmasi
	_ "neosim_go/internal/modules/farmasi/farmasi"
	_ "neosim_go/internal/modules/farmasi/gudang"
	_ "neosim_go/internal/modules/farmasi/obat"

	// Artikel
	_ "neosim_go/internal/modules/artikel/artikel"
	_ "neosim_go/internal/modules/artikel/kategori"
	// =============== Modules ===============
)

func main() {

	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Echo Instance
	e := echo.New()
	e.Logger = logger.InitLogger(cfg.LogLevel) // Inisialisasi logger terstruktur (JSON) ke Console dan File
	e.HTTPErrorHandler = appErrors.Handler     // global error handler khusus AppError

	// 3. Global Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(cfg.CORS))

	e.Use(middleware.RequestID())           // Harus paling atas agar ID tersedia
	e.Use(middleware.Recover())             // Menangkap panic agar tidak crash
	e.Use(logger.RequestLoggerMiddleware()) // Middleware logging custom kita

	// 4. Health Check
	e.GET("/", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"message": "Neosim API is running",
		})
	})

	// 5. Database
	db, err := cfg.ConnectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer config.CloseDB(db)

	// 6. Redis
	redisClient, err := cfg.ConnectRedis()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	defer config.CloseRedis(redisClient)

	// 7. Register semua module — inject cfg, db, redis sekaligus
	apps.RegisterModules(cfg, db, redisClient, e)

	// 8. Swagger UI (DEV only)
	if cfg.Env == "development" {
		// Swagger UI tersedia di /swagger/index.html
		e.GET("/swagger/*", echo.WrapHandler(httpSwagger.Handler(
			httpSwagger.UIConfig(map[string]string{
				"displayRequestDuration": "true",
			}),
		)))

		// Sajikan file HTML terpisah dari folder docs/rapidoc.html
		e.GET("/docs", func(c *echo.Context) error {
			http.ServeFile(c.Response(), c.Request(), "docs/rapidoc.html")
			return nil
		})
	}

	// Debug: uncomment untuk cek routes terdaftar
	for _, r := range e.Router().Routes() {
		log.Printf("-------------------------------------")
		log.Printf("%-7s %s", r.Method, r.Path)
	}

	// ─── Upload File ─────────────────────────────────────────────────────────────
	// Argumen pertama "/uploads" adalah path di URL browser.
	// Argumen kedua "./uploads" adalah folder fisik di penyimpanan server Anda.
	// Inisialisasi jwtManager terlebih dahulu (pastikan variabel cfg sudah ada)
	jwtManager := utils.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTAccessTokenExpMinutes,
		cfg.JWTRefreshTokenExpDays,
	)
	// Buat instance middleware JWT Anda
	jwtMiddleware := authMiddlewares.JWTMiddleware(jwtManager, db)
	// Daftarkan static folder dengan proteksi JWT
	// Pengguna wajib mengirimkan Header "Authorization: Bearer <token>" saat membuka link foto
	e.Static("/uploads", "./uploads", jwtMiddleware)
	// ─────────────────────────────────────────────────────────────────────────────

	// 9. Start Server
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
