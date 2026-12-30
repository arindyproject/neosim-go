package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// PenerimaanRepository defines database operations for Penerimaan.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type PenerimaanRepository interface {
	CreatePenerimaan(ctx context.Context,m *models.Penerimaan) error
	GetPenerimaanByID(ctx context.Context,id int64) (*models.Penerimaan, error)
	ListPenerimaan(ctx context.Context,page, pageSize int, filter *dto.FilterPenerimaanRequest) ([]models.Penerimaan, int64, error)
	UpdatePenerimaan(ctx context.Context,m *models.Penerimaan) error
	DeletePenerimaan(ctx context.Context,id int64, deletedBy int64) error
}

// PenerimaanService defines business logic operations for Penerimaan.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type PenerimaanService interface {
	CreatePenerimaan(ctx context.Context,req *dto.CreatePenerimaanRequest, actor he.AuthContext) (*dto.PenerimaanResponse, error)
	GetPenerimaanByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.PenerimaanResponse, error)
	ListPenerimaan(ctx context.Context,page, pageSize int, filter *dto.FilterPenerimaanRequest, actor he.AuthContext) ([]dto.PenerimaanResponse, int64, error)
	UpdatePenerimaan(ctx context.Context,id int64, req *dto.UpdatePenerimaanRequest, actor he.AuthContext) (*dto.PenerimaanResponse, error)
	DeletePenerimaan(ctx context.Context,id int64, actor he.AuthContext) error
}
