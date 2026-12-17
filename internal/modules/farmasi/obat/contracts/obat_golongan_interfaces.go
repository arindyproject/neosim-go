package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatGolonganRepository defines database operations for ObatGolongan.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatGolonganRepository interface {
	CreateObatGolongan(ctx context.Context, m *models.ObatGolongan) error
	GetObatGolonganByID(ctx context.Context, id int64) (*models.ObatGolongan, error)
	GetObatGolonganByCode(ctx context.Context, code string) (*models.ObatGolongan, error)
	GetObatGolonganByLabel(ctx context.Context, label string) (*models.ObatGolongan, error)
	ListObatGolongan(ctx context.Context, page, pageSize int, filter *dto.FilterObatGolonganRequest) ([]models.ObatGolongan, int64, error)
	ListSelectObatGolongan(ctx context.Context, search string) ([]models.ObatGolongan, error)
	UpdateObatGolongan(ctx context.Context, m *models.ObatGolongan) error
	DeleteObatGolongan(ctx context.Context, id int64, deletedBy int64) error
}

// ObatGolonganService defines business logic operations for ObatGolongan.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatGolonganService interface {
	CreateObatGolongan(ctx context.Context, req *dto.CreateObatGolonganRequest, actor he.AuthContext) (*dto.ObatGolonganResponse, error)
	GetObatGolonganByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatGolonganResponse, error)
	ListObatGolongan(ctx context.Context, page, pageSize int, filter *dto.FilterObatGolonganRequest, actor he.AuthContext) ([]dto.ObatGolonganResponse, int64, error)
	ListSelectObatGolongan(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatGolonganSelectResponse, error)
	UpdateObatGolongan(ctx context.Context, id int64, req *dto.UpdateObatGolonganRequest, actor he.AuthContext) (*dto.ObatGolonganResponse, error)
	DeleteObatGolongan(ctx context.Context, id int64, actor he.AuthContext) error
}
