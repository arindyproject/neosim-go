package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MasterSupplierRepository defines database operations for MasterSupplier.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MasterSupplierRepository interface {
	CreateMasterSupplier(ctx context.Context,m *models.MasterSupplier) error
	GetMasterSupplierByID(ctx context.Context,id int64) (*models.MasterSupplier, error)
	ListMasterSupplier(ctx context.Context,page, pageSize int, filter *dto.FilterMasterSupplierRequest) ([]models.MasterSupplier, int64, error)
	UpdateMasterSupplier(ctx context.Context,m *models.MasterSupplier) error
	DeleteMasterSupplier(ctx context.Context,id int64, deletedBy int64) error
}

// MasterSupplierService defines business logic operations for MasterSupplier.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MasterSupplierService interface {
	CreateMasterSupplier(ctx context.Context,req *dto.CreateMasterSupplierRequest, actor he.AuthContext) (*dto.MasterSupplierResponse, error)
	GetMasterSupplierByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MasterSupplierResponse, error)
	ListMasterSupplier(ctx context.Context,page, pageSize int, filter *dto.FilterMasterSupplierRequest, actor he.AuthContext) ([]dto.MasterSupplierResponse, int64, error)
	UpdateMasterSupplier(ctx context.Context,id int64, req *dto.UpdateMasterSupplierRequest, actor he.AuthContext) (*dto.MasterSupplierResponse, error)
	DeleteMasterSupplier(ctx context.Context,id int64, actor he.AuthContext) error
}
