package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// StokKartuRepository defines database operations for StokKartu.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type StokKartuRepository interface {
	CreateStokKartu(ctx context.Context,m *models.StokKartu) error
	GetStokKartuByID(ctx context.Context,id int64) (*models.StokKartu, error)
	ListStokKartu(ctx context.Context,page, pageSize int, filter *dto.FilterStokKartuRequest) ([]models.StokKartu, int64, error)
	UpdateStokKartu(ctx context.Context,m *models.StokKartu) error
	DeleteStokKartu(ctx context.Context,id int64, deletedBy int64) error
}

// StokKartuService defines business logic operations for StokKartu.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type StokKartuService interface {
	CreateStokKartu(ctx context.Context,req *dto.CreateStokKartuRequest, actor he.AuthContext) (*dto.StokKartuResponse, error)
	GetStokKartuByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.StokKartuResponse, error)
	ListStokKartu(ctx context.Context,page, pageSize int, filter *dto.FilterStokKartuRequest, actor he.AuthContext) ([]dto.StokKartuResponse, int64, error)
	UpdateStokKartu(ctx context.Context,id int64, req *dto.UpdateStokKartuRequest, actor he.AuthContext) (*dto.StokKartuResponse, error)
	DeleteStokKartu(ctx context.Context,id int64, actor he.AuthContext) error
}
