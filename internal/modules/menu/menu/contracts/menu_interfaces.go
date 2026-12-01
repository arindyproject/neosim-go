package contracts

import (
	"context"
	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/modules/menu/menu/models"
	he "neosim_go/internal/shared/httputil"
)

// MenuRepository defines database operations for Menu.
// Diimplementasikan oleh struct 'repository' (lihat repositories/repository.go
// & repositories/menu_repository.go).
type MenuRepository interface {
	CreateMenu(ctx context.Context, m *models.Menu) error
	GetMenuByID(ctx context.Context, id int64) (*models.Menu, error)
	ListSelectMenu(ctx context.Context, search string) ([]models.Menu, error)
	ListMenu(ctx context.Context, page, pageSize int, filter *dto.FilterMenuRequest) ([]models.Menu, int64, error)
	ListMenuAll(ctx context.Context, filter *dto.FilterMenuRequest) ([]models.Menu, error)
	UpdateMenu(ctx context.Context, m *models.Menu) error
	DeleteMenu(ctx context.Context, id int64, deletedBy int64) error
	HasChildren(ctx context.Context, id int64) (bool, error)
}

// MenuService defines business logic operations for Menu.
// Diimplementasikan oleh struct 'service' (lihat services/service.go
// & services/menu_service.go).
type MenuService interface {
	CreateMenu(ctx context.Context, req *dto.CreateMenuRequest, actor he.AuthContext) (*dto.MenuResponse, error)
	GetMenuByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.MenuResponse, error)
	ListMenuSelect(ctx context.Context, search string, actor he.AuthContext) ([]dto.MenuSelectResponse, error)
	ListMenu(ctx context.Context, page, pageSize int, filter *dto.FilterMenuRequest, actor he.AuthContext) ([]dto.MenuResponse, int64, error)
	UpdateMenu(ctx context.Context, id int64, req *dto.UpdateMenuRequest, actor he.AuthContext) (*dto.MenuResponse, error)
	DeleteMenu(ctx context.Context, id int64, actor he.AuthContext) error

	ListMenuTree(ctx context.Context, filter *dto.FilterMenuRequest, actor he.AuthContext) ([]*dto.MenuTreeResponse, error)
}
