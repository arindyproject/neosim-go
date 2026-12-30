package services

import (
	"context"
	"errors"
	"net/http"
	"time"
	"strings"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

// Semua method di bawah ini ditempelkan ke struct 'service' yang sama dengan
// entitas utama (lihat services/service.go). s.repo, s.buildCreator, dan
// s.buildAuditMaps dipakai ulang langsung — tidak perlu field/param baru.

// ── Create ────────────────────────────────────────────────────────────────────
func (s *service) CreateSuratPesananItem(ctx context.Context,req *dto.CreateSuratPesananItemRequest, actor he.AuthContext) (*dto.SuratPesananItemResponse, error) {
	can, err := s.canCreateSuratPesananItem(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat SuratPesananItem baru.", nil)
	}

	m := &models.SuratPesananItem{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   &actor.UserID,
		UpdatedBy:   &actor.UserID,
	}
	if err := s.repo.CreateSuratPesananItem(ctx,m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx,m.CreatedBy)

	return dto.ToSuratPesananItemResponse(dto.SuratPesananItemResponseParams{
		SuratPesananItem: m,
		Creator:       creator,
		Updater:       creator, // saat create, creator dan updater sama
	}), nil
}


// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetSuratPesananItemByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.SuratPesananItemResponse, error) {
	can, err := s.canReadSuratPesananItem(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat SuratPesananItem.", nil)
	}

	m, err := s.repo.GetSuratPesananItemByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("SuratPesananItem tidak ditemukan")
	}

	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToSuratPesananItemResponse(dto.SuratPesananItemResponseParams{
		SuratPesananItem: m,
		Creator:       creator,
		Updater:       updater,
	}), nil
}


// ── List ──────────────────────────────────────────────────────────────────────	
func (s *service) ListSuratPesananItem(ctx context.Context,page, pageSize int, filter *dto.FilterSuratPesananItemRequest, actor he.AuthContext) ([]dto.SuratPesananItemResponse, int64, error) {
	can, err := s.canReadSuratPesananItem(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar SuratPesananItem.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterSuratPesananItemRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}
	items, total, err := s.repo.ListSuratPesananItem(ctx,page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMapsForSuratPesananItem(ctx,items)
	return dto.ToSuratPesananItemListResponse(items, creatorsMap, updatersMap), total, nil
}


// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateSuratPesananItem(ctx context.Context,id int64, req *dto.UpdateSuratPesananItemRequest, actor he.AuthContext) (*dto.SuratPesananItemResponse, error) {
	can, err := s.canUpdateSuratPesananItem(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah SuratPesananItem.", nil)
	}

	m, err := s.repo.GetSuratPesananItemByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("SuratPesananItem tidak ditemukan")
	}
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Description != nil {
		m.Description = req.Description
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateSuratPesananItem(ctx,m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToSuratPesananItemResponse(dto.SuratPesananItemResponseParams{
		SuratPesananItem: m,
		Creator:       creator,
		Updater:       updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteSuratPesananItem(ctx context.Context,id int64, actor he.AuthContext) error {
	can, err := s.canDeleteSuratPesananItem(ctx,actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus SuratPesananItem.", nil)
	}

	m, err := s.repo.GetSuratPesananItemByID(ctx,id)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("SuratPesananItem tidak ditemukan")
	}
	return s.repo.DeleteSuratPesananItem(ctx,id, actor.UserID)
}

// ── helper khusus SuratPesananItem (nama fungsi unik agar tidak bentrok) ───────

func (s *service) buildAuditMapsForSuratPesananItem(ctx context.Context,items []models.SuratPesananItem) (map[int64]*he.UserData, map[int64]*he.UserData) {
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

	users, err := s.userRepo.GetByIDs(ctx,ids) // ← 1 query total, bukan 40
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


