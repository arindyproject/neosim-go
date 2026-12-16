package obat

import (
	"neosim_go/internal/modules/farmasi/obat/handlers"
	authMiddlewares "neosim_go/internal/modules/auth/middlewares"
	"neosim_go/internal/shared/utils"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, h *handlers.FarmasiObatHandler, jwtManager *utils.JWTManager, db *gorm.DB) {
	jwt := authMiddlewares.JWTMiddleware(jwtManager, db)
	g := e.Group("/api/v1/farmasi/obat", jwt)
	g.GET("", h.ListObat)
	g.GET("/:id", h.GetObatByID)
	g.POST("", h.CreateObat)
	g.PUT("/:id", h.UpdateObat)
	g.DELETE("/:id", h.DeleteObat)
	gObatJenis := e.Group("/api/v1/farmasi/obat/obat_jeniss", jwt)
	gObatJenis.GET("", h.ListObatJenis)
	gObatJenis.GET("/:id", h.GetObatJenisByID)
	gObatJenis.POST("", h.CreateObatJenis)
	gObatJenis.PUT("/:id", h.UpdateObatJenis)
	gObatJenis.DELETE("/:id", h.DeleteObatJenis)
	// GEN:ITEM_ROUTES
}
