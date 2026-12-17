package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatJenisRepository defines database operations for ObatJenis.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatJenisRepository interface {
	CreateObatJenis(ctx context.Context, m *models.ObatJenis) error
	GetObatJenisByID(ctx context.Context, id int64) (*models.ObatJenis, error)
	GetObatJenisByLabel(ctx context.Context, label string) (*models.ObatJenis, error)
	GetObatJenisByCode(ctx context.Context, code string) (*models.ObatJenis, error)
	ListObatJenis(ctx context.Context, page, pageSize int, filter *dto.FilterObatJenisRequest) ([]models.ObatJenis, int64, error)
	ListSelectObatJenis(ctx context.Context, search string) ([]models.ObatJenis, error)
	UpdateObatJenis(ctx context.Context, m *models.ObatJenis) error
	DeleteObatJenis(ctx context.Context, id int64, deletedBy int64) error
}

// ObatJenisService defines business logic operations for ObatJenis.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatJenisService interface {
	CreateObatJenis(ctx context.Context, req *dto.CreateObatJenisRequest, actor he.AuthContext) (*dto.ObatJenisResponse, error)
	GetObatJenisByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatJenisResponse, error)
	ListObatJenis(ctx context.Context, page, pageSize int, filter *dto.FilterObatJenisRequest, actor he.AuthContext) ([]dto.ObatJenisResponse, int64, error)
	ListSelectObatJenis(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatJenisSelectResponse, error)
	UpdateObatJenis(ctx context.Context, id int64, req *dto.UpdateObatJenisRequest, actor he.AuthContext) (*dto.ObatJenisResponse, error)
	DeleteObatJenis(ctx context.Context, id int64, actor he.AuthContext) error
}
