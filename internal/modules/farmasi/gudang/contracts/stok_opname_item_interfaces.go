package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// StokOpnameItemRepository defines database operations for StokOpnameItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type StokOpnameItemRepository interface {
	CreateStokOpnameItem(ctx context.Context,m *models.StokOpnameItem) error
	GetStokOpnameItemByID(ctx context.Context,id int64) (*models.StokOpnameItem, error)
	ListStokOpnameItem(ctx context.Context,page, pageSize int, filter *dto.FilterStokOpnameItemRequest) ([]models.StokOpnameItem, int64, error)
	UpdateStokOpnameItem(ctx context.Context,m *models.StokOpnameItem) error
	DeleteStokOpnameItem(ctx context.Context,id int64, deletedBy int64) error
}

// StokOpnameItemService defines business logic operations for StokOpnameItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type StokOpnameItemService interface {
	CreateStokOpnameItem(ctx context.Context,req *dto.CreateStokOpnameItemRequest, actor he.AuthContext) (*dto.StokOpnameItemResponse, error)
	GetStokOpnameItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.StokOpnameItemResponse, error)
	ListStokOpnameItem(ctx context.Context,page, pageSize int, filter *dto.FilterStokOpnameItemRequest, actor he.AuthContext) ([]dto.StokOpnameItemResponse, int64, error)
	UpdateStokOpnameItem(ctx context.Context,id int64, req *dto.UpdateStokOpnameItemRequest, actor he.AuthContext) (*dto.StokOpnameItemResponse, error)
	DeleteStokOpnameItem(ctx context.Context,id int64, actor he.AuthContext) error
}
