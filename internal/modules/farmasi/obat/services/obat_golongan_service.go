package services

import (
	"context"
	"net/http"
	"strings"
	"time"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

// Semua method di bawah ini ditempelkan ke struct 'service' yang sama dengan
// entitas utama (lihat services/service.go). s.repo, s.buildCreator, dan
// s.buildAuditMaps dipakai ulang langsung — tidak perlu field/param baru.

// ── Create ────────────────────────────────────────────────────────────────────
func (s *service) CreateObatGolongan(ctx context.Context, req *dto.CreateObatGolonganRequest, actor he.AuthContext) (*dto.ObatGolonganResponse, error) {
	can, err := s.canCreateObatGolongan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat ObatGolongan baru.", nil)
	}

	// cek duplikat code
	data, err := s.repo.GetObatGolonganByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if data != nil {
		return nil, appErrors.Wrap(http.StatusConflict, "ObatGolongan dengan kode ini sudah ada", nil)
	}

	// cek duplikat label
	data, err = s.repo.GetObatGolonganByLabel(ctx, req.Label)
	if err != nil {
		return nil, err
	}
	if data != nil {
		return nil, appErrors.Wrap(http.StatusConflict, "ObatGolongan dengan label ini sudah ada", nil)
	}

	m := &models.ObatGolongan{
		Code:      req.Code,
		Label:     req.Label,
		FHIRCode:  req.FHIRCode,
		CreatedBy: &actor.UserID,
		UpdatedBy: &actor.UserID,
	}
	if err := s.repo.CreateObatGolongan(ctx, m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx, m.CreatedBy)

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatGolonganSelectList)

	return dto.ToObatGolonganResponse(dto.ObatGolonganResponseParams{
		ObatGolongan: m,
		Creator:      creator,
		Updater:      creator, // saat create, creator dan updater sama
	}), nil
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetObatGolonganByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatGolonganResponse, error) {
	can, err := s.canReadObatGolongan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat ObatGolongan.", nil)
	}

	m, err := s.repo.GetObatGolonganByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "ObatGolongan tidak ditemukan", nil)
	}

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToObatGolonganResponse(dto.ObatGolonganResponseParams{
		ObatGolongan: m,
		Creator:      creator,
		Updater:      updater,
	}), nil
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (s *service) ListSelectObatGolongan(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatGolonganSelectResponse, error) {
	can, err := s.canReadObatGolongan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar ObatGolongan.", nil)
	}

	ctxs := context.Background()
	cacheKey := cacheKeyObatGolonganSelectList(search)

	// 1. Cek Cache
	var cachedRes []dto.ObatGolonganSelectResponse
	if s.cache.Get(ctxs, cacheKey, &cachedRes) {
		return cachedRes, nil
	}

	items, err := s.repo.ListSelectObatGolongan(ctx, search)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, appErrors.Wrap(http.StatusNotFound, "data ObatGolongan tidak ditemukan", nil)
	}

	res := dto.ToObatGolonganSelectResponse(items)

	s.cache.SetDefault(ctxs, cacheKey, res)
	return res, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListObatGolongan(ctx context.Context, page, pageSize int, filter *dto.FilterObatGolonganRequest, actor he.AuthContext) ([]dto.ObatGolonganResponse, int64, error) {
	can, err := s.canReadObatGolongan(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar ObatGolongan.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterObatGolonganRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}

	items, total, err := s.repo.ListObatGolongan(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMapsForObatGolongan(ctx, items)
	return dto.ToObatGolonganListResponse(items, creatorsMap, updatersMap), total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateObatGolongan(ctx context.Context, id int64, req *dto.UpdateObatGolonganRequest, actor he.AuthContext) (*dto.ObatGolonganResponse, error) {
	can, err := s.canUpdateObatGolongan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah ObatGolongan.", nil)
	}

	m, err := s.repo.GetObatGolonganByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "ObatGolongan tidak ditemukan", nil)
	}

	// cek duplikat code
	if req.Code != nil && *req.Code != m.Code {
		data, err := s.repo.GetObatGolonganByCode(ctx, *req.Code)
		if err != nil {
			return nil, err
		}
		if data != nil {
			return nil, appErrors.Wrap(http.StatusConflict, "ObatGolongan dengan kode ini sudah digunakan", nil)
		}
	}

	// cek duplikat label
	if req.Label != nil && *req.Label != m.Label {
		data, err := s.repo.GetObatGolonganByLabel(ctx, *req.Label)
		if err != nil {
			return nil, err
		}
		if data != nil {
			return nil, appErrors.Wrap(http.StatusConflict, "ObatGolongan dengan label ini sudah digunakan", nil)
		}
	}

	// update field yang diubah
	if req.Code != nil {
		m.Code = *req.Code
	}
	if req.Label != nil {
		m.Label = *req.Label
	}
	if req.FHIRCode != nil {
		m.FHIRCode = req.FHIRCode
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateObatGolongan(ctx, m); err != nil {
		return nil, err
	}

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatGolonganSelectList)

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToObatGolonganResponse(dto.ObatGolonganResponseParams{
		ObatGolongan: m,
		Creator:      creator,
		Updater:      updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteObatGolongan(ctx context.Context, id int64, actor he.AuthContext) error {
	can, err := s.canDeleteObatGolongan(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus ObatGolongan.", nil)
	}

	m, err := s.repo.GetObatGolonganByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return appErrors.Wrap(http.StatusNotFound, "ObatGolongan tidak ditemukan", nil)
	}

	if err := s.repo.DeleteObatGolongan(ctx, id, actor.UserID); err != nil {
		return err
	}

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatGolonganSelectList)
	return nil
}

// ── helper khusus ObatGolongan (nama fungsi unik agar tidak bentrok) ───────

func (s *service) buildAuditMapsForObatGolongan(ctx context.Context, items []models.ObatGolongan) (map[int64]*he.UserData, map[int64]*he.UserData) {
	idSet := make(map[int64]struct{})
	for _, item := range items {
		if item.CreatedBy != nil {
			idSet[*item.CreatedBy] = struct{}{}
		}
		if item.UpdatedBy != nil {
			idSet[*item.UpdatedBy] = struct{}{}
		}
	}
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	users, err := s.userRepo.GetByIDs(ctx, ids) // ← 1 query total
	if err != nil {
		return map[int64]*he.UserData{}, map[int64]*he.UserData{}
	}

	userMap := make(map[int64]*he.UserData, len(users))
	for _, u := range users {
		userMap[u.ID] = &he.UserData{ID: u.ID, Username: u.Username, Name: u.Name}
	}
	// creator dan updater share map yang sama
	return userMap, userMap
}
