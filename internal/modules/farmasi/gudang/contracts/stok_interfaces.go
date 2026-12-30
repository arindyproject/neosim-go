package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// StokRepository defines database operations for Stok.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type StokRepository interface {
	CreateStok(ctx context.Context,m *models.Stok) error
	GetStokByID(ctx context.Context,id int64) (*models.Stok, error)
	ListStok(ctx context.Context,page, pageSize int, filter *dto.FilterStokRequest) ([]models.Stok, int64, error)
	UpdateStok(ctx context.Context,m *models.Stok) error
	DeleteStok(ctx context.Context,id int64, deletedBy int64) error
}

// StokService defines business logic operations for Stok.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type StokService interface {
	CreateStok(ctx context.Context,req *dto.CreateStokRequest, actor he.AuthContext) (*dto.StokResponse, error)
	GetStokByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.StokResponse, error)
	ListStok(ctx context.Context,page, pageSize int, filter *dto.FilterStokRequest, actor he.AuthContext) ([]dto.StokResponse, int64, error)
	UpdateStok(ctx context.Context,id int64, req *dto.UpdateStokRequest, actor he.AuthContext) (*dto.StokResponse, error)
	DeleteStok(ctx context.Context,id int64, actor he.AuthContext) error
}
