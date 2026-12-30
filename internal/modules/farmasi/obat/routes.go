package obat

import (
	authMiddlewares "neosim_go/internal/modules/auth/middlewares"
	"neosim_go/internal/modules/farmasi/obat/handlers"
	"neosim_go/internal/shared/utils"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, h *handlers.FarmasiObatHandler, jwtManager *utils.JWTManager, db *gorm.DB) {
	jwt := authMiddlewares.JWTMiddleware(jwtManager, db)
	g := e.Group("/api/v1/farmasi/obat", jwt)
	g.GET("", h.ListObat)
	g.GET("/select", h.ListSelectObat)
	g.GET("/:id", h.GetObatByID)
	g.GET("/:barcode/barcode", h.GetObatByBarcode)
	g.POST("", h.CreateObat)
	g.PUT("/:id", h.UpdateObat)
	g.DELETE("/:id", h.DeleteObat)

	gObatJenis := e.Group("/api/v1/farmasi/obat/obat_jeniss", jwt)
	gObatJenis.GET("", h.ListObatJenis)
	gObatJenis.GET("/select", h.ListSelectObatJenis)
	gObatJenis.GET("/:id", h.GetObatJenisByID)
	gObatJenis.POST("", h.CreateObatJenis)
	gObatJenis.PUT("/:id", h.UpdateObatJenis)
	gObatJenis.DELETE("/:id", h.DeleteObatJenis)

	gObatKategori := e.Group("/api/v1/farmasi/obat/obat_kategoris", jwt)
	gObatKategori.GET("", h.ListObatKategori)
	gObatKategori.GET("/select", h.ListSelectObatKategori)
	gObatKategori.GET("/:id", h.GetObatKategoriByID)
	gObatKategori.POST("", h.CreateObatKategori)
	gObatKategori.PUT("/:id", h.UpdateObatKategori)
	gObatKategori.DELETE("/:id", h.DeleteObatKategori)

	gObatSatuan := e.Group("/api/v1/farmasi/obat/obat_satuans", jwt)
	gObatSatuan.GET("", h.ListObatSatuan)
	gObatSatuan.GET("/select", h.ListSelectObatSatuan)
	gObatSatuan.GET("/:id", h.GetObatSatuanByID)
	gObatSatuan.POST("", h.CreateObatSatuan)
	gObatSatuan.PUT("/:id", h.UpdateObatSatuan)
	gObatSatuan.DELETE("/:id", h.DeleteObatSatuan)

	gObatGolongan := e.Group("/api/v1/farmasi/obat/obat_golongans", jwt)
	gObatGolongan.GET("", h.ListObatGolongan)
	gObatGolongan.GET("/select", h.ListSelectObatGolongan)
	gObatGolongan.GET("/:id", h.GetObatGolonganByID)
	gObatGolongan.POST("", h.CreateObatGolongan)
	gObatGolongan.PUT("/:id", h.UpdateObatGolongan)
	gObatGolongan.DELETE("/:id", h.DeleteObatGolongan)

	gObatRak := e.Group("/api/v1/farmasi/obat/obat_raks", jwt)
	gObatRak.GET("", h.ListObatRak)
	gObatRak.GET("/:id", h.GetObatRakByID)
	gObatRak.POST("", h.CreateObatRak)
	gObatRak.PUT("/:id", h.UpdateObatRak)
	gObatRak.DELETE("/:id", h.DeleteObatRak)

	gObatLog := e.Group("/api/v1/farmasi/obat/obat_logs", jwt)
	gObatLog.GET("", h.ListObatLog)
	gObatLog.GET("/:id", h.GetObatLogByID)
	gObatLog.DELETE("/:id", h.DeleteObatLog)
	// GEN:ITEM_ROUTES
}
