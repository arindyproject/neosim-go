package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// PemusnahanItemRepository defines database operations for PemusnahanItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type PemusnahanItemRepository interface {
	CreatePemusnahanItem(ctx context.Context,m *models.PemusnahanItem) error
	GetPemusnahanItemByID(ctx context.Context,id int64) (*models.PemusnahanItem, error)
	ListPemusnahanItem(ctx context.Context,page, pageSize int, filter *dto.FilterPemusnahanItemRequest) ([]models.PemusnahanItem, int64, error)
	UpdatePemusnahanItem(ctx context.Context,m *models.PemusnahanItem) error
	DeletePemusnahanItem(ctx context.Context,id int64, deletedBy int64) error
}

// PemusnahanItemService defines business logic operations for PemusnahanItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type PemusnahanItemService interface {
	CreatePemusnahanItem(ctx context.Context,req *dto.CreatePemusnahanItemRequest, actor he.AuthContext) (*dto.PemusnahanItemResponse, error)
	GetPemusnahanItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.PemusnahanItemResponse, error)
	ListPemusnahanItem(ctx context.Context,page, pageSize int, filter *dto.FilterPemusnahanItemRequest, actor he.AuthContext) ([]dto.PemusnahanItemResponse, int64, error)
	UpdatePemusnahanItem(ctx context.Context,id int64, req *dto.UpdatePemusnahanItemRequest, actor he.AuthContext) (*dto.PemusnahanItemResponse, error)
	DeletePemusnahanItem(ctx context.Context,id int64, actor he.AuthContext) error
}
