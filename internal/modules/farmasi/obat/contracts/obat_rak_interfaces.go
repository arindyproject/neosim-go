package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatRakRepository defines database operations for ObatRak.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatRakRepository interface {
	CreateObatRak(ctx context.Context,m *models.ObatRak) error
	GetObatRakByID(ctx context.Context,id int64) (*models.ObatRak, error)
	ListObatRak(ctx context.Context,page, pageSize int, filter *dto.FilterObatRakRequest) ([]models.ObatRak, int64, error)
	UpdateObatRak(ctx context.Context,m *models.ObatRak) error
	DeleteObatRak(ctx context.Context,id int64, deletedBy int64) error
}

// ObatRakService defines business logic operations for ObatRak.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatRakService interface {
	CreateObatRak(ctx context.Context,req *dto.CreateObatRakRequest, actor he.AuthContext) (*dto.ObatRakResponse, error)
	GetObatRakByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.ObatRakResponse, error)
	ListObatRak(ctx context.Context,page, pageSize int, filter *dto.FilterObatRakRequest, actor he.AuthContext) ([]dto.ObatRakResponse, int64, error)
	UpdateObatRak(ctx context.Context,id int64, req *dto.UpdateObatRakRequest, actor he.AuthContext) (*dto.ObatRakResponse, error)
	DeleteObatRak(ctx context.Context,id int64, actor he.AuthContext) error
}
