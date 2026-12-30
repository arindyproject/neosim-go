package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MutasiRepository defines database operations for Mutasi.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MutasiRepository interface {
	CreateMutasi(ctx context.Context,m *models.Mutasi) error
	GetMutasiByID(ctx context.Context,id int64) (*models.Mutasi, error)
	ListMutasi(ctx context.Context,page, pageSize int, filter *dto.FilterMutasiRequest) ([]models.Mutasi, int64, error)
	UpdateMutasi(ctx context.Context,m *models.Mutasi) error
	DeleteMutasi(ctx context.Context,id int64, deletedBy int64) error
}

// MutasiService defines business logic operations for Mutasi.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MutasiService interface {
	CreateMutasi(ctx context.Context,req *dto.CreateMutasiRequest, actor he.AuthContext) (*dto.MutasiResponse, error)
	GetMutasiByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MutasiResponse, error)
	ListMutasi(ctx context.Context,page, pageSize int, filter *dto.FilterMutasiRequest, actor he.AuthContext) ([]dto.MutasiResponse, int64, error)
	UpdateMutasi(ctx context.Context,id int64, req *dto.UpdateMutasiRequest, actor he.AuthContext) (*dto.MutasiResponse, error)
	DeleteMutasi(ctx context.Context,id int64, actor he.AuthContext) error
}
