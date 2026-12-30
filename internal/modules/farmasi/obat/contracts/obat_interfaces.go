package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// FarmasiObatRepository defines database operations for FarmasiObat.
// Diimplementasikan oleh struct 'repository' (lihat repositories/repository.go
// & repositories/obat_repository.go).
type FarmasiObatRepository interface {
	CreateObat(ctx context.Context, m *models.FarmasiObat) error
	GetObatByID(ctx context.Context, id int64) (*models.FarmasiObat, error)
	GetObatByBarcode(ctx context.Context, barcode string) (*models.FarmasiObat, error)
	ListObat(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiObatRequest) ([]models.FarmasiObat, int64, error)
	UpdateObat(ctx context.Context, m *models.FarmasiObat, kategoris []models.ObatKategori, ket *string) error
	ListSelectObat(ctx context.Context, search string) ([]models.FarmasiObat, error)
	DeleteObat(ctx context.Context, id int64, deletedBy int64, alasanMenghapus *string) error
	FindObatDuplicates(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error)
	CountObatRef(ctx context.Context, model any, ids []int64) (int64, error)
}

// FarmasiObatService defines business logic operations for FarmasiObat.
// Diimplementasikan oleh struct 'service' (lihat services/service.go
// & services/obat_service.go).
type FarmasiObatService interface {
	CreateObat(ctx context.Context, req *dto.CreateFarmasiObatRequest, actor he.AuthContext) (*dto.FarmasiObatResponse, error)
	GetObatByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiObatResponse, error)
	GetObatByBarcode(ctx context.Context, barcode string, actor he.AuthContext) (*dto.FarmasiObatResponse, error)
	ListSelectObat(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatSelectResponse, error)
	ListObat(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiObatRequest, actor he.AuthContext) ([]dto.FarmasiObatResponse, int64, error)
	UpdateObat(ctx context.Context, id int64, req *dto.UpdateFarmasiObatRequest, actor he.AuthContext) (*dto.FarmasiObatResponse, error)
	DeleteObat(ctx context.Context, id int64, req *dto.DeleteFarmasiObatRequest, actor he.AuthContext) error
	CheckObatDuplicate(ctx context.Context, c dto.DuplicateCriteria, excludeID int64, actor he.AuthContext) ([]dto.DuplicateMatch, error)
}
