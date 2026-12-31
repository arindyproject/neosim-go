package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// FarmasiGudangRepository defines database operations for FarmasiGudang.
// Diimplementasikan oleh struct 'repository' (lihat repositories/repository.go
// & repositories/gudang_repository.go).
type FarmasiGudangRepository interface {
	// Read
	ListGudang(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiGudangRequest) ([]models.FarmasiGudang, int64, error)
	ListSelectGudang(ctx context.Context, search string) ([]models.FarmasiGudang, error)
	GetGudangByID(ctx context.Context, id int64) (*models.FarmasiGudang, error)
	GetGudangByCode(ctx context.Context, code string) (*models.FarmasiGudang, error)
	GetDeletedGudangByID(ctx context.Context, id int64) (*models.FarmasiGudang, error)
	FindGudangDuplicates(ctx context.Context, criteria dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error)

	// Write
	CreateGudang(ctx context.Context, m *models.FarmasiGudang) error
	UpdateGudang(ctx context.Context, m *models.FarmasiGudang) error
	ToggleGudangAktif(ctx context.Context, id, updatedBy int64) error
	DeleteGudang(ctx context.Context, id, deletedBy int64) error
	RestoreGudang(ctx context.Context, id, restoredBy int64) error
}

// FarmasiGudangService defines business logic operations for FarmasiGudang.
// Diimplementasikan oleh struct 'service' (lihat services/service.go
// & services/gudang_service.go).
type FarmasiGudangService interface {
	// Read
	ListGudang(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiGudangRequest, actor he.AuthContext) ([]dto.FarmasiGudangResponse, int64, error)
	ListSelectGudang(ctx context.Context, search string, actor he.AuthContext) ([]dto.GudangSelectResponse, error)
	GetGudangByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	GetGudangByCode(ctx context.Context, code string, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	CheckDuplicateGudang(ctx context.Context, criteria dto.DuplicateCriteria, excludeID int64, actor he.AuthContext) ([]dto.DuplicateMatch, error)

	// Write
	CreateGudang(ctx context.Context, req *dto.CreateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	UpdateGudang(ctx context.Context, id int64, req *dto.UpdateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	ToggleGudangAktif(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	DeleteGudang(ctx context.Context, id int64, actor he.AuthContext) error
	RestoreGudang(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
}
