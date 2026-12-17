package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatSatuanRepository defines database operations for ObatSatuan.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatSatuanRepository interface {
	CreateObatSatuan(ctx context.Context, m *models.ObatSatuan) error
	GetObatSatuanByID(ctx context.Context, id int64) (*models.ObatSatuan, error)
	GetObatSatuanByCode(ctx context.Context, code string) (*models.ObatSatuan, error)
	GetObatSatuanByLabel(ctx context.Context, label string) (*models.ObatSatuan, error)
	ListObatSatuan(ctx context.Context, page, pageSize int, filter *dto.FilterObatSatuanRequest) ([]models.ObatSatuan, int64, error)
	ListSelectObatSatuan(ctx context.Context, search string) ([]models.ObatSatuan, error)
	UpdateObatSatuan(ctx context.Context, m *models.ObatSatuan) error
	DeleteObatSatuan(ctx context.Context, id int64, deletedBy int64) error
}

// ObatSatuanService defines business logic operations for ObatSatuan.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatSatuanService interface {
	CreateObatSatuan(ctx context.Context, req *dto.CreateObatSatuanRequest, actor he.AuthContext) (*dto.ObatSatuanResponse, error)
	GetObatSatuanByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatSatuanResponse, error)
	ListObatSatuan(ctx context.Context, page, pageSize int, filter *dto.FilterObatSatuanRequest, actor he.AuthContext) ([]dto.ObatSatuanResponse, int64, error)
	ListSelectObatSatuan(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatSatuanSelectResponse, error)
	UpdateObatSatuan(ctx context.Context, id int64, req *dto.UpdateObatSatuanRequest, actor he.AuthContext) (*dto.ObatSatuanResponse, error)
	DeleteObatSatuan(ctx context.Context, id int64, actor he.AuthContext) error
}
