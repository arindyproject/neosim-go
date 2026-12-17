package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatKategoriRepository defines database operations for ObatKategori.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatKategoriRepository interface {
	CreateObatKategori(ctx context.Context, m *models.ObatKategori) error
	GetObatKategoriByID(ctx context.Context, id int64) (*models.ObatKategori, error)
	GetObatKategoriByCode(ctx context.Context, code string) (*models.ObatKategori, error)
	GetObatKategoriByLabel(ctx context.Context, label string) (*models.ObatKategori, error)
	ListObatKategori(ctx context.Context, page, pageSize int, filter *dto.FilterObatKategoriRequest) ([]models.ObatKategori, int64, error)
	ListSelectObatKategori(ctx context.Context, search string) ([]models.ObatKategori, error)
	UpdateObatKategori(ctx context.Context, m *models.ObatKategori) error
	DeleteObatKategori(ctx context.Context, id int64, deletedBy int64) error
}

// ObatKategoriService defines business logic operations for ObatKategori.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatKategoriService interface {
	CreateObatKategori(ctx context.Context, req *dto.CreateObatKategoriRequest, actor he.AuthContext) (*dto.ObatKategoriResponse, error)
	GetObatKategoriByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatKategoriResponse, error)
	ListObatKategori(ctx context.Context, page, pageSize int, filter *dto.FilterObatKategoriRequest, actor he.AuthContext) ([]dto.ObatKategoriResponse, int64, error)
	ListSelectObatKategori(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatKategoriSelectResponse, error)
	UpdateObatKategori(ctx context.Context, id int64, req *dto.UpdateObatKategoriRequest, actor he.AuthContext) (*dto.ObatKategoriResponse, error)
	DeleteObatKategori(ctx context.Context, id int64, actor he.AuthContext) error
}
