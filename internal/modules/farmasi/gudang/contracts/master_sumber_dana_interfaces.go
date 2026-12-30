package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MasterSumberDanaRepository defines database operations for MasterSumberDana.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MasterSumberDanaRepository interface {
	CreateMasterSumberDana(ctx context.Context,m *models.MasterSumberDana) error
	GetMasterSumberDanaByID(ctx context.Context,id int64) (*models.MasterSumberDana, error)
	ListMasterSumberDana(ctx context.Context,page, pageSize int, filter *dto.FilterMasterSumberDanaRequest) ([]models.MasterSumberDana, int64, error)
	UpdateMasterSumberDana(ctx context.Context,m *models.MasterSumberDana) error
	DeleteMasterSumberDana(ctx context.Context,id int64, deletedBy int64) error
}

// MasterSumberDanaService defines business logic operations for MasterSumberDana.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MasterSumberDanaService interface {
	CreateMasterSumberDana(ctx context.Context,req *dto.CreateMasterSumberDanaRequest, actor he.AuthContext) (*dto.MasterSumberDanaResponse, error)
	GetMasterSumberDanaByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MasterSumberDanaResponse, error)
	ListMasterSumberDana(ctx context.Context,page, pageSize int, filter *dto.FilterMasterSumberDanaRequest, actor he.AuthContext) ([]dto.MasterSumberDanaResponse, int64, error)
	UpdateMasterSumberDana(ctx context.Context,id int64, req *dto.UpdateMasterSumberDanaRequest, actor he.AuthContext) (*dto.MasterSumberDanaResponse, error)
	DeleteMasterSumberDana(ctx context.Context,id int64, actor he.AuthContext) error
}
