package contracts

import (
	"context"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	he "neosim_go/internal/shared/httputil"
)

// MemberRepository defines database operations for Member.
// Diimplementasikan oleh struct 'repository' yang sama dengan entitas utama
// sub-module ini (lihat repositories/repository.go) — TIDAK ADA struct baru.
// Method diberi suffix nama item agar tidak bentrok saat di-embed ke
// contracts.Repository.
type MemberRepository interface {
	CreateMember(ctx context.Context,m *models.Member) error
	GetMemberByID(ctx context.Context,id int64) (*models.Member, error)
	ListMember(ctx context.Context,page, pageSize int, filter *dto.FilterMemberRequest) ([]models.Member, int64, error)
	UpdateMember(ctx context.Context,m *models.Member) error
	DeleteMember(ctx context.Context,id int64, deletedBy int64) error
}

// MemberService defines business logic operations for Member.
// Diimplementasikan oleh struct 'service' yang sama dengan entitas utama.
type MemberService interface {
	CreateMember(ctx context.Context,req *dto.CreateMemberRequest, actor he.AuthContext) (*dto.MemberResponse, error)
	GetMemberByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MemberResponse, error)
	ListMember(ctx context.Context,page, pageSize int, filter *dto.FilterMemberRequest, actor he.AuthContext) ([]dto.MemberResponse, int64, error)
	UpdateMember(ctx context.Context,id int64, req *dto.UpdateMemberRequest, actor he.AuthContext) (*dto.MemberResponse, error)
	DeleteMember(ctx context.Context,id int64, actor he.AuthContext) error
}
