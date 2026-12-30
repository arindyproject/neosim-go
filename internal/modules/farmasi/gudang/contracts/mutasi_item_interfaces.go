package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MutasiItemRepository defines database operations for MutasiItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MutasiItemRepository interface {
	CreateMutasiItem(ctx context.Context,m *models.MutasiItem) error
	GetMutasiItemByID(ctx context.Context,id int64) (*models.MutasiItem, error)
	ListMutasiItem(ctx context.Context,page, pageSize int, filter *dto.FilterMutasiItemRequest) ([]models.MutasiItem, int64, error)
	UpdateMutasiItem(ctx context.Context,m *models.MutasiItem) error
	DeleteMutasiItem(ctx context.Context,id int64, deletedBy int64) error
}

// MutasiItemService defines business logic operations for MutasiItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MutasiItemService interface {
	CreateMutasiItem(ctx context.Context,req *dto.CreateMutasiItemRequest, actor he.AuthContext) (*dto.MutasiItemResponse, error)
	GetMutasiItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MutasiItemResponse, error)
	ListMutasiItem(ctx context.Context,page, pageSize int, filter *dto.FilterMutasiItemRequest, actor he.AuthContext) ([]dto.MutasiItemResponse, int64, error)
	UpdateMutasiItem(ctx context.Context,id int64, req *dto.UpdateMutasiItemRequest, actor he.AuthContext) (*dto.MutasiItemResponse, error)
	DeleteMutasiItem(ctx context.Context,id int64, actor he.AuthContext) error
}
