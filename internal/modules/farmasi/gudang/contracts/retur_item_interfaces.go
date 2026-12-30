package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// ReturItemRepository defines database operations for ReturItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ReturItemRepository interface {
	CreateReturItem(ctx context.Context,m *models.ReturItem) error
	GetReturItemByID(ctx context.Context,id int64) (*models.ReturItem, error)
	ListReturItem(ctx context.Context,page, pageSize int, filter *dto.FilterReturItemRequest) ([]models.ReturItem, int64, error)
	UpdateReturItem(ctx context.Context,m *models.ReturItem) error
	DeleteReturItem(ctx context.Context,id int64, deletedBy int64) error
}

// ReturItemService defines business logic operations for ReturItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ReturItemService interface {
	CreateReturItem(ctx context.Context,req *dto.CreateReturItemRequest, actor he.AuthContext) (*dto.ReturItemResponse, error)
	GetReturItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.ReturItemResponse, error)
	ListReturItem(ctx context.Context,page, pageSize int, filter *dto.FilterReturItemRequest, actor he.AuthContext) ([]dto.ReturItemResponse, int64, error)
	UpdateReturItem(ctx context.Context,id int64, req *dto.UpdateReturItemRequest, actor he.AuthContext) (*dto.ReturItemResponse, error)
	DeleteReturItem(ctx context.Context,id int64, actor he.AuthContext) error
}
