package services

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

// Semua method di bawah ini ditempelkan ke struct 'service' yang sama dengan
// entitas utama (lihat services/service.go). s.repo, s.buildCreator, dan
// s.buildAuditMaps dipakai ulang langsung — tidak perlu field/param baru.

// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetObatLogByID(ctx context.Context, obatID int64, page, pageSize int, filter *dto.FilterObatLogRequest, actor he.AuthContext) ([]dto.ObatLogResponse, int64, error) {
	can, err := s.canReadObatLog(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat ObatLog.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	if filter == nil {
		filter = &dto.FilterObatLogRequest{}
	}
	filter.ObatID = obatID // ID dari path selalu menang
	filter.Aksi = strings.ToUpper(strings.TrimSpace(filter.Aksi))
	filter.Field = strings.ToLower(strings.TrimSpace(filter.Field))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "desc"
	}

	items, total, err := s.repo.ListObatLog(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creators := s.buildCreatorMapForObatLog(ctx, items)
	return dto.ToObatLogListResponse(items, creators), total, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest, actor he.AuthContext) ([]dto.ObatLogResponse, int64, error) {
	can, err := s.canReadObatLog(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar ObatLog.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	if filter == nil {
		filter = &dto.FilterObatLogRequest{}
	}
	filter.Aksi = strings.ToUpper(strings.TrimSpace(filter.Aksi))
	filter.Field = strings.ToLower(strings.TrimSpace(filter.Field))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "desc"
	}

	items, total, err := s.repo.ListObatLog(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creators := s.buildCreatorMapForObatLog(ctx, items)
	return dto.ToObatLogListResponse(items, creators), total, nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteObatLog(ctx context.Context, id int64, actor he.AuthContext) error {
	can, err := s.canDeleteObatLog(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus ObatLog.", nil)
	}

	m, err := s.repo.GetObatLogByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("ObatLog tidak ditemukan")
	}
	return s.repo.DeleteObatLog(ctx, id, actor.UserID)
}

// ── helper khusus ObatLog (nama fungsi unik agar tidak bentrok) ───────
func (s *service) buildAuditMapsForObatLog(ctx context.Context, items []models.ObatLog) (map[int64]*he.UserData, map[int64]*he.UserData) {
	idSet := make(map[int64]struct{})
	for _, item := range items {
		if item.CreatedBy != nil {
			idSet[*item.CreatedBy] = struct{}{}
		}

	}
	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	users, err := s.userRepo.GetByIDs(ctx, ids) // ← 1 query total, bukan 40
	if err != nil {
		return map[int64]*he.UserData{}, map[int64]*he.UserData{}
	}

	userMap := make(map[int64]*he.UserData, len(users))
	for _, u := range users {
		userMap[u.ID] = &he.UserData{ID: u.ID, Username: u.Username, Name: u.Name}
	}
	// creator dan updater sekarang share map yang sama — reuse otomatis, kode lebih pendek juga
	return userMap, userMap
}

// ── Helper ────────────────────────────────────────────────────────────────────
func (s *service) buildCreatorMapForObatLog(ctx context.Context, items []models.ObatLog) map[int64]*he.UserData {
	idSet := make(map[int64]struct{})
	for _, item := range items {
		if item.CreatedBy != nil {
			idSet[*item.CreatedBy] = struct{}{}
		}
	}
	if len(idSet) == 0 {
		return map[int64]*he.UserData{}
	}

	ids := make([]int64, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	users, err := s.userRepo.GetByIDs(ctx, ids)
	if err != nil {
		return map[int64]*he.UserData{}
	}

	userMap := make(map[int64]*he.UserData, len(users))
	for _, u := range users {
		userMap[u.ID] = &he.UserData{ID: u.ID, Username: u.Username, Name: u.Name}
	}
	return userMap
}
