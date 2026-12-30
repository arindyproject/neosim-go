package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// ReturRepository defines database operations for Retur.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ReturRepository interface {
	CreateRetur(ctx context.Context,m *models.Retur) error
	GetReturByID(ctx context.Context,id int64) (*models.Retur, error)
	ListRetur(ctx context.Context,page, pageSize int, filter *dto.FilterReturRequest) ([]models.Retur, int64, error)
	UpdateRetur(ctx context.Context,m *models.Retur) error
	DeleteRetur(ctx context.Context,id int64, deletedBy int64) error
}

// ReturService defines business logic operations for Retur.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ReturService interface {
	CreateRetur(ctx context.Context,req *dto.CreateReturRequest, actor he.AuthContext) (*dto.ReturResponse, error)
	GetReturByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.ReturResponse, error)
	ListRetur(ctx context.Context,page, pageSize int, filter *dto.FilterReturRequest, actor he.AuthContext) ([]dto.ReturResponse, int64, error)
	UpdateRetur(ctx context.Context,id int64, req *dto.UpdateReturRequest, actor he.AuthContext) (*dto.ReturResponse, error)
	DeleteRetur(ctx context.Context,id int64, actor he.AuthContext) error
}
