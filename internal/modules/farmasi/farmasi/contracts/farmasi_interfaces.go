package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/farmasi/dto"
	"neosim_go/internal/modules/farmasi/farmasi/models"
	he "neosim_go/internal/shared/httputil"
)

// FarmasiRepository defines database operations for Farmasi.
// Diimplementasikan oleh struct 'repository' (lihat repositories/repository.go
// & repositories/farmasi_repository.go).
type FarmasiRepository interface {
	CreateFarmasi(ctx context.Context,m *models.Farmasi) error
	GetFarmasiByID(ctx context.Context,id int64) (*models.Farmasi, error)
	ListFarmasi(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiRequest) ([]models.Farmasi, int64, error)
	UpdateFarmasi(ctx context.Context,m *models.Farmasi) error
	DeleteFarmasi(ctx context.Context,id int64, deletedBy int64) error
}

// FarmasiService defines business logic operations for Farmasi.
// Diimplementasikan oleh struct 'service' (lihat services/service.go
// & services/farmasi_service.go).
type FarmasiService interface {
	CreateFarmasi(ctx context.Context,req *dto.CreateFarmasiRequest, actor he.AuthContext) (*dto.FarmasiResponse, error)
	GetFarmasiByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.FarmasiResponse, error)
	ListFarmasi(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiRequest, actor he.AuthContext) ([]dto.FarmasiResponse, int64, error)
	UpdateFarmasi(ctx context.Context,id int64, req *dto.UpdateFarmasiRequest, actor he.AuthContext) (*dto.FarmasiResponse, error)
	DeleteFarmasi(ctx context.Context,id int64, actor he.AuthContext) error
}
