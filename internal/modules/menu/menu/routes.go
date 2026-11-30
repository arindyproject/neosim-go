package menu

import (
	authMiddlewares "neosim_go/internal/modules/auth/middlewares"
	"neosim_go/internal/modules/menu/menu/handlers"
	"neosim_go/internal/shared/utils"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, h *handlers.MenuHandler, jwtManager *utils.JWTManager, db *gorm.DB) {
	jwt := authMiddlewares.JWTMiddleware(jwtManager, db)
	g := e.Group("/api/v1/menu", jwt)
	g.GET("", h.ListMenu)
	g.GET("/select", h.ListSelectMenu)
	g.GET("/tree", h.ListMenuTree)
	g.GET("/:id", h.GetMenuByID)
	g.POST("", h.CreateMenu)
	g.PUT("/:id", h.UpdateMenu)
	g.DELETE("/:id", h.DeleteMenu)
	// GEN:ITEM_ROUTES
}
