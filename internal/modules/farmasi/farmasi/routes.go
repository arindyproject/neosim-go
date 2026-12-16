package farmasi

import (
	"neosim_go/internal/modules/farmasi/farmasi/handlers"
	authMiddlewares "neosim_go/internal/modules/auth/middlewares"
	"neosim_go/internal/shared/utils"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, h *handlers.FarmasiHandler, jwtManager *utils.JWTManager, db *gorm.DB) {
	jwt := authMiddlewares.JWTMiddleware(jwtManager, db)
	g := e.Group("/api/v1/farmasi", jwt)
	g.GET("", h.ListFarmasi)
	g.GET("/:id", h.GetFarmasiByID)
	g.POST("", h.CreateFarmasi)
	g.PUT("/:id", h.UpdateFarmasi)
	g.DELETE("/:id", h.DeleteFarmasi)
	// GEN:ITEM_ROUTES
}
