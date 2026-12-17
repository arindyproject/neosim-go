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
func (s *service) CreateObatSatuan(ctx context.Context, req *dto.CreateObatSatuanRequest, actor he.AuthContext) (*dto.ObatSatuanResponse, error) {
	can, err := s.canCreateObatSatuan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat ObatSatuan baru.", nil)
	}

	// cek duplikat code
	data, err := s.repo.GetObatSatuanByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if data != nil {
		return nil, appErrors.Wrap(http.StatusConflict, "ObatSatuan dengan kode ini sudah ada", nil)
	}

	// cek duplikat label
	data, err = s.repo.GetObatSatuanByLabel(ctx, req.Label)
	if err != nil {
		return nil, err
	}
	if data != nil {
		return nil, appErrors.Wrap(http.StatusConflict, "ObatSatuan dengan label ini sudah ada", nil)
	}

	m := &models.ObatSatuan{
		Code:      req.Code,
		Label:     req.Label,
		FHIRCode:  req.FHIRCode,
		CreatedBy: &actor.UserID,
		UpdatedBy: &actor.UserID,
	}
	if err := s.repo.CreateObatSatuan(ctx, m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx, m.CreatedBy)

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatSatuanSelectList)

	return dto.ToObatSatuanResponse(dto.ObatSatuanResponseParams{
		ObatSatuan: m,
		Creator:    creator,
		Updater:    creator, // saat create, creator dan updater sama
	}), nil
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetObatSatuanByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.ObatSatuanResponse, error) {
	can, err := s.canReadObatSatuan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat ObatSatuan.", nil)
	}

	m, err := s.repo.GetObatSatuanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "ObatSatuan tidak ditemukan", nil)
	}

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToObatSatuanResponse(dto.ObatSatuanResponseParams{
		ObatSatuan: m,
		Creator:    creator,
		Updater:    updater,
	}), nil
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (s *service) ListSelectObatSatuan(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatSatuanSelectResponse, error) {
	can, err := s.canReadObatSatuan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar ObatSatuan.", nil)
	}

	ctxs := context.Background()
	cacheKey := cacheKeyObatSatuanSelectList(search)

	// 1. Cek Cache
	var cachedRes []dto.ObatSatuanSelectResponse
	if s.cache.Get(ctxs, cacheKey, &cachedRes) {
		return cachedRes, nil
	}

	items, err := s.repo.ListSelectObatSatuan(ctx, search)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, appErrors.Wrap(http.StatusNotFound, "data ObatSatuan tidak ditemukan", nil)
	}

	res := dto.ToObatSatuanSelectResponse(items)

	s.cache.SetDefault(ctxs, cacheKey, res)
	return res, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListObatSatuan(ctx context.Context, page, pageSize int, filter *dto.FilterObatSatuanRequest, actor he.AuthContext) ([]dto.ObatSatuanResponse, int64, error) {
	can, err := s.canReadObatSatuan(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar ObatSatuan.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterObatSatuanRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}

	items, total, err := s.repo.ListObatSatuan(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMapsForObatSatuan(ctx, items)
	return dto.ToObatSatuanListResponse(items, creatorsMap, updatersMap), total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateObatSatuan(ctx context.Context, id int64, req *dto.UpdateObatSatuanRequest, actor he.AuthContext) (*dto.ObatSatuanResponse, error) {
	can, err := s.canUpdateObatSatuan(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah ObatSatuan.", nil)
	}

	m, err := s.repo.GetObatSatuanByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "ObatSatuan tidak ditemukan", nil)
	}

	// cek duplikat code
	if req.Code != nil && *req.Code != m.Code {
		data, err := s.repo.GetObatSatuanByCode(ctx, *req.Code)
		if err != nil {
			return nil, err
		}
		if data != nil {
			return nil, appErrors.Wrap(http.StatusConflict, "ObatSatuan dengan kode ini sudah digunakan", nil)
		}
	}

	// cek duplikat label
	if req.Label != nil && *req.Label != m.Label {
		data, err := s.repo.GetObatSatuanByLabel(ctx, *req.Label)
		if err != nil {
			return nil, err
		}
		if data != nil {
			return nil, appErrors.Wrap(http.StatusConflict, "ObatSatuan dengan label ini sudah digunakan", nil)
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

	if err := s.repo.UpdateObatSatuan(ctx, m); err != nil {
		return nil, err
	}

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatSatuanSelectList)

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToObatSatuanResponse(dto.ObatSatuanResponseParams{
		ObatSatuan: m,
		Creator:    creator,
		Updater:    updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteObatSatuan(ctx context.Context, id int64, actor he.AuthContext) error {
	can, err := s.canDeleteObatSatuan(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus ObatSatuan.", nil)
	}

	m, err := s.repo.GetObatSatuanByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return appErrors.Wrap(http.StatusNotFound, "ObatSatuan tidak ditemukan", nil)
	}

	if err := s.repo.DeleteObatSatuan(ctx, id, actor.UserID); err != nil {
		return err
	}

	// Invalidate Cache
	s.cache.InvalidateList(context.Background(), cachePrefixObatSatuanSelectList)
	return nil
}

// ── helper khusus ObatSatuan (nama fungsi unik agar tidak bentrok) ───────

func (s *service) buildAuditMapsForObatSatuan(ctx context.Context, items []models.ObatSatuan) (map[int64]*he.UserData, map[int64]*he.UserData) {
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
