package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// StokOpnameRepository defines database operations for StokOpname.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type StokOpnameRepository interface {
	CreateStokOpname(ctx context.Context,m *models.StokOpname) error
	GetStokOpnameByID(ctx context.Context,id int64) (*models.StokOpname, error)
	ListStokOpname(ctx context.Context,page, pageSize int, filter *dto.FilterStokOpnameRequest) ([]models.StokOpname, int64, error)
	UpdateStokOpname(ctx context.Context,m *models.StokOpname) error
	DeleteStokOpname(ctx context.Context,id int64, deletedBy int64) error
}

// StokOpnameService defines business logic operations for StokOpname.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type StokOpnameService interface {
	CreateStokOpname(ctx context.Context,req *dto.CreateStokOpnameRequest, actor he.AuthContext) (*dto.StokOpnameResponse, error)
	GetStokOpnameByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.StokOpnameResponse, error)
	ListStokOpname(ctx context.Context,page, pageSize int, filter *dto.FilterStokOpnameRequest, actor he.AuthContext) ([]dto.StokOpnameResponse, int64, error)
	UpdateStokOpname(ctx context.Context,id int64, req *dto.UpdateStokOpnameRequest, actor he.AuthContext) (*dto.StokOpnameResponse, error)
	DeleteStokOpname(ctx context.Context,id int64, actor he.AuthContext) error
}
