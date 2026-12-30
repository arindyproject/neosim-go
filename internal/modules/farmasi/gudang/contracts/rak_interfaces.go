package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// RakRepository defines database operations for Rak.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type RakRepository interface {
	CreateRak(ctx context.Context,m *models.Rak) error
	GetRakByID(ctx context.Context,id int64) (*models.Rak, error)
	ListRak(ctx context.Context,page, pageSize int, filter *dto.FilterRakRequest) ([]models.Rak, int64, error)
	UpdateRak(ctx context.Context,m *models.Rak) error
	DeleteRak(ctx context.Context,id int64, deletedBy int64) error
}

// RakService defines business logic operations for Rak.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type RakService interface {
	CreateRak(ctx context.Context,req *dto.CreateRakRequest, actor he.AuthContext) (*dto.RakResponse, error)
	GetRakByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.RakResponse, error)
	ListRak(ctx context.Context,page, pageSize int, filter *dto.FilterRakRequest, actor he.AuthContext) ([]dto.RakResponse, int64, error)
	UpdateRak(ctx context.Context,id int64, req *dto.UpdateRakRequest, actor he.AuthContext) (*dto.RakResponse, error)
	DeleteRak(ctx context.Context,id int64, actor he.AuthContext) error
}
