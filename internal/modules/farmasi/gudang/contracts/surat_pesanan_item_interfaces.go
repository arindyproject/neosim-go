package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// SuratPesananItemRepository defines database operations for SuratPesananItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type SuratPesananItemRepository interface {
	CreateSuratPesananItem(ctx context.Context,m *models.SuratPesananItem) error
	GetSuratPesananItemByID(ctx context.Context,id int64) (*models.SuratPesananItem, error)
	ListSuratPesananItem(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananItemRequest) ([]models.SuratPesananItem, int64, error)
	UpdateSuratPesananItem(ctx context.Context,m *models.SuratPesananItem) error
	DeleteSuratPesananItem(ctx context.Context,id int64, deletedBy int64) error
}

// SuratPesananItemService defines business logic operations for SuratPesananItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type SuratPesananItemService interface {
	CreateSuratPesananItem(ctx context.Context,req *dto.CreateSuratPesananItemRequest, actor he.AuthContext) (*dto.SuratPesananItemResponse, error)
	GetSuratPesananItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.SuratPesananItemResponse, error)
	ListSuratPesananItem(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananItemRequest, actor he.AuthContext) ([]dto.SuratPesananItemResponse, int64, error)
	UpdateSuratPesananItem(ctx context.Context,id int64, req *dto.UpdateSuratPesananItemRequest, actor he.AuthContext) (*dto.SuratPesananItemResponse, error)
	DeleteSuratPesananItem(ctx context.Context,id int64, actor he.AuthContext) error
}
