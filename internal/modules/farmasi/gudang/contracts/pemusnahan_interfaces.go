package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// PemusnahanRepository defines database operations for Pemusnahan.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type PemusnahanRepository interface {
	CreatePemusnahan(ctx context.Context,m *models.Pemusnahan) error
	GetPemusnahanByID(ctx context.Context,id int64) (*models.Pemusnahan, error)
	ListPemusnahan(ctx context.Context,page, pageSize int, filter *dto.FilterPemusnahanRequest) ([]models.Pemusnahan, int64, error)
	UpdatePemusnahan(ctx context.Context,m *models.Pemusnahan) error
	DeletePemusnahan(ctx context.Context,id int64, deletedBy int64) error
}

// PemusnahanService defines business logic operations for Pemusnahan.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type PemusnahanService interface {
	CreatePemusnahan(ctx context.Context,req *dto.CreatePemusnahanRequest, actor he.AuthContext) (*dto.PemusnahanResponse, error)
	GetPemusnahanByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.PemusnahanResponse, error)
	ListPemusnahan(ctx context.Context,page, pageSize int, filter *dto.FilterPemusnahanRequest, actor he.AuthContext) ([]dto.PemusnahanResponse, int64, error)
	UpdatePemusnahan(ctx context.Context,id int64, req *dto.UpdatePemusnahanRequest, actor he.AuthContext) (*dto.PemusnahanResponse, error)
	DeletePemusnahan(ctx context.Context,id int64, actor he.AuthContext) error
}
