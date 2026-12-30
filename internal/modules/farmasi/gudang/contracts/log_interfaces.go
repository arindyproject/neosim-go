package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// LogRepository defines database operations for Log.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type LogRepository interface {
	CreateLog(ctx context.Context,m *models.Log) error
	GetLogByID(ctx context.Context,id int64) (*models.Log, error)
	ListLog(ctx context.Context,page, pageSize int, filter *dto.FilterLogRequest) ([]models.Log, int64, error)
	UpdateLog(ctx context.Context,m *models.Log) error
	DeleteLog(ctx context.Context,id int64, deletedBy int64) error
}

// LogService defines business logic operations for Log.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type LogService interface {
	CreateLog(ctx context.Context,req *dto.CreateLogRequest, actor he.AuthContext) (*dto.LogResponse, error)
	GetLogByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.LogResponse, error)
	ListLog(ctx context.Context,page, pageSize int, filter *dto.FilterLogRequest, actor he.AuthContext) ([]dto.LogResponse, int64, error)
	UpdateLog(ctx context.Context,id int64, req *dto.UpdateLogRequest, actor he.AuthContext) (*dto.LogResponse, error)
	DeleteLog(ctx context.Context,id int64, actor he.AuthContext) error
}
