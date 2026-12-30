package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MasterTipePembayaranRepository defines database operations for MasterTipePembayaran.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MasterTipePembayaranRepository interface {
	CreateMasterTipePembayaran(ctx context.Context,m *models.MasterTipePembayaran) error
	GetMasterTipePembayaranByID(ctx context.Context,id int64) (*models.MasterTipePembayaran, error)
	ListMasterTipePembayaran(ctx context.Context,page, pageSize int, filter *dto.FilterMasterTipePembayaranRequest) ([]models.MasterTipePembayaran, int64, error)
	UpdateMasterTipePembayaran(ctx context.Context,m *models.MasterTipePembayaran) error
	DeleteMasterTipePembayaran(ctx context.Context,id int64, deletedBy int64) error
}

// MasterTipePembayaranService defines business logic operations for MasterTipePembayaran.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MasterTipePembayaranService interface {
	CreateMasterTipePembayaran(ctx context.Context,req *dto.CreateMasterTipePembayaranRequest, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error)
	GetMasterTipePembayaranByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error)
	ListMasterTipePembayaran(ctx context.Context,page, pageSize int, filter *dto.FilterMasterTipePembayaranRequest, actor he.AuthContext) ([]dto.MasterTipePembayaranResponse, int64, error)
	UpdateMasterTipePembayaran(ctx context.Context,id int64, req *dto.UpdateMasterTipePembayaranRequest, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error)
	DeleteMasterTipePembayaran(ctx context.Context,id int64, actor he.AuthContext) error
}
