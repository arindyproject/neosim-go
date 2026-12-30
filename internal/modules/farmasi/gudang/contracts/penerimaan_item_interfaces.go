package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// PenerimaanItemRepository defines database operations for PenerimaanItem.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type PenerimaanItemRepository interface {
	CreatePenerimaanItem(ctx context.Context,m *models.PenerimaanItem) error
	GetPenerimaanItemByID(ctx context.Context,id int64) (*models.PenerimaanItem, error)
	ListPenerimaanItem(ctx context.Context,page, pageSize int, filter *dto.FilterPenerimaanItemRequest) ([]models.PenerimaanItem, int64, error)
	UpdatePenerimaanItem(ctx context.Context,m *models.PenerimaanItem) error
	DeletePenerimaanItem(ctx context.Context,id int64, deletedBy int64) error
}

// PenerimaanItemService defines business logic operations for PenerimaanItem.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type PenerimaanItemService interface {
	CreatePenerimaanItem(ctx context.Context,req *dto.CreatePenerimaanItemRequest, actor he.AuthContext) (*dto.PenerimaanItemResponse, error)
	GetPenerimaanItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.PenerimaanItemResponse, error)
	ListPenerimaanItem(ctx context.Context,page, pageSize int, filter *dto.FilterPenerimaanItemRequest, actor he.AuthContext) ([]dto.PenerimaanItemResponse, int64, error)
	UpdatePenerimaanItem(ctx context.Context,id int64, req *dto.UpdatePenerimaanItemRequest, actor he.AuthContext) (*dto.PenerimaanItemResponse, error)
	DeletePenerimaanItem(ctx context.Context,id int64, actor he.AuthContext) error
}
