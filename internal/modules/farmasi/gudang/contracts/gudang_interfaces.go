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
	CreateGudang(ctx context.Context,m *models.FarmasiGudang) error
	GetGudangByID(ctx context.Context,id int64) (*models.FarmasiGudang, error)
	ListGudang(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiGudangRequest) ([]models.FarmasiGudang, int64, error)
	UpdateGudang(ctx context.Context,m *models.FarmasiGudang) error
	DeleteGudang(ctx context.Context,id int64, deletedBy int64) error
}

// FarmasiGudangService defines business logic operations for FarmasiGudang.
// Diimplementasikan oleh struct 'service' (lihat services/service.go
// & services/gudang_service.go).
type FarmasiGudangService interface {
	CreateGudang(ctx context.Context,req *dto.CreateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	GetGudangByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	ListGudang(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiGudangRequest, actor he.AuthContext) ([]dto.FarmasiGudangResponse, int64, error)
	UpdateGudang(ctx context.Context,id int64, req *dto.UpdateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error)
	DeleteGudang(ctx context.Context,id int64, actor he.AuthContext) error
}
