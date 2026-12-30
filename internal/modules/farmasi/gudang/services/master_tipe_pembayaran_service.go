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
func (s *service) CreateMasterTipePembayaran(ctx context.Context,req *dto.CreateMasterTipePembayaranRequest, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error) {
	can, err := s.canCreateMasterTipePembayaran(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat MasterTipePembayaran baru.", nil)
	}

	m := &models.MasterTipePembayaran{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   &actor.UserID,
		UpdatedBy:   &actor.UserID,
	}
	if err := s.repo.CreateMasterTipePembayaran(ctx,m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx,m.CreatedBy)

	return dto.ToMasterTipePembayaranResponse(dto.MasterTipePembayaranResponseParams{
		MasterTipePembayaran: m,
		Creator:       creator,
		Updater:       creator, // saat create, creator dan updater sama
	}), nil
}


// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetMasterTipePembayaranByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error) {
	can, err := s.canReadMasterTipePembayaran(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat MasterTipePembayaran.", nil)
	}

	m, err := s.repo.GetMasterTipePembayaranByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("MasterTipePembayaran tidak ditemukan")
	}

	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToMasterTipePembayaranResponse(dto.MasterTipePembayaranResponseParams{
		MasterTipePembayaran: m,
		Creator:       creator,
		Updater:       updater,
	}), nil
}


// ── List ──────────────────────────────────────────────────────────────────────	
func (s *service) ListMasterTipePembayaran(ctx context.Context,page, pageSize int, filter *dto.FilterMasterTipePembayaranRequest, actor he.AuthContext) ([]dto.MasterTipePembayaranResponse, int64, error) {
	can, err := s.canReadMasterTipePembayaran(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar MasterTipePembayaran.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterMasterTipePembayaranRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}
	items, total, err := s.repo.ListMasterTipePembayaran(ctx,page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMapsForMasterTipePembayaran(ctx,items)
	return dto.ToMasterTipePembayaranListResponse(items, creatorsMap, updatersMap), total, nil
}


// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateMasterTipePembayaran(ctx context.Context,id int64, req *dto.UpdateMasterTipePembayaranRequest, actor he.AuthContext) (*dto.MasterTipePembayaranResponse, error) {
	can, err := s.canUpdateMasterTipePembayaran(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah MasterTipePembayaran.", nil)
	}

	m, err := s.repo.GetMasterTipePembayaranByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("MasterTipePembayaran tidak ditemukan")
	}
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Description != nil {
		m.Description = req.Description
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateMasterTipePembayaran(ctx,m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToMasterTipePembayaranResponse(dto.MasterTipePembayaranResponseParams{
		MasterTipePembayaran: m,
		Creator:       creator,
		Updater:       updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteMasterTipePembayaran(ctx context.Context,id int64, actor he.AuthContext) error {
	can, err := s.canDeleteMasterTipePembayaran(ctx,actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus MasterTipePembayaran.", nil)
	}

	m, err := s.repo.GetMasterTipePembayaranByID(ctx,id)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("MasterTipePembayaran tidak ditemukan")
	}
	return s.repo.DeleteMasterTipePembayaran(ctx,id, actor.UserID)
}

// ── helper khusus MasterTipePembayaran (nama fungsi unik agar tidak bentrok) ───────

func (s *service) buildAuditMapsForMasterTipePembayaran(ctx context.Context,items []models.MasterTipePembayaran) (map[int64]*he.UserData, map[int64]*he.UserData) {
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


