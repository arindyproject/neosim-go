package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	he "neosim_go/internal/shared/httputil"
)

// ObatLogRepository defines database operations for ObatLog.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type ObatLogRepository interface {
	GetObatLogByID(ctx context.Context, id int64) (*models.ObatLog, error)
	ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest) ([]models.ObatLog, int64, error)
	DeleteObatLog(ctx context.Context, id int64, deletedBy int64) error
}

// ObatLogService defines business logic operations for ObatLog.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type ObatLogService interface {
	GetObatLogByID(ctx context.Context, obatID int64, page, pageSize int, filter *dto.FilterObatLogRequest, actor he.AuthContext) ([]dto.ObatLogResponse, int64, error)
	ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest, actor he.AuthContext) ([]dto.ObatLogResponse, int64, error)
	DeleteObatLog(ctx context.Context, id int64, actor he.AuthContext) error
}
