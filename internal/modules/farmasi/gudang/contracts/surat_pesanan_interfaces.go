package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// SuratPesananRepository defines database operations for SuratPesanan.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type SuratPesananRepository interface {
	CreateSuratPesanan(ctx context.Context,m *models.SuratPesanan) error
	GetSuratPesananByID(ctx context.Context,id int64) (*models.SuratPesanan, error)
	ListSuratPesanan(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananRequest) ([]models.SuratPesanan, int64, error)
	UpdateSuratPesanan(ctx context.Context,m *models.SuratPesanan) error
	DeleteSuratPesanan(ctx context.Context,id int64, deletedBy int64) error
}

// SuratPesananService defines business logic operations for SuratPesanan.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type SuratPesananService interface {
	CreateSuratPesanan(ctx context.Context,req *dto.CreateSuratPesananRequest, actor he.AuthContext) (*dto.SuratPesananResponse, error)
	GetSuratPesananByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.SuratPesananResponse, error)
	ListSuratPesanan(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananRequest, actor he.AuthContext) ([]dto.SuratPesananResponse, int64, error)
	UpdateSuratPesanan(ctx context.Context,id int64, req *dto.UpdateSuratPesananRequest, actor he.AuthContext) (*dto.SuratPesananResponse, error)
	DeleteSuratPesanan(ctx context.Context,id int64, actor he.AuthContext) error
}
