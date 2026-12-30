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

// ── Create ────────────────────────────────────────────────────────────────────
func (s *service) CreateGudang(ctx context.Context,req *dto.CreateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	can, err := s.canCreateFarmasiGudang(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat FarmasiGudang baru.", nil)
	}

	m := &models.FarmasiGudang{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   &actor.UserID,
		UpdatedBy:   &actor.UserID,
	}
	if err := s.repo.CreateGudang(ctx,m); err != nil {
		return nil, err
	}
	
	creator := s.buildCreator(ctx,m.CreatedBy)

	return dto.ToFarmasiGudangResponse(dto.FarmasiGudangResponseParams{
		FarmasiGudang: m,
		Creator:    creator,
		Updater:    creator,
	}), nil
}


// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetGudangByID(ctx context.Context,id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	can, err := s.canReadFarmasiGudang(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk Melihat FarmasiGudang.", nil)
	}

	m, err := s.repo.GetGudangByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("FarmasiGudang tidak ditemukan")
	}
	
	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToFarmasiGudangResponse(dto.FarmasiGudangResponseParams{
		FarmasiGudang: m,
		Creator:    creator,
		Updater:    updater,
	}), nil
}


// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListGudang(ctx context.Context,page, pageSize int, filter *dto.FilterFarmasiGudangRequest, actor he.AuthContext) ([]dto.FarmasiGudangResponse, int64, error) {
	can, err := s.canReadFarmasiGudang(ctx,actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar FarmasiGudang.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterFarmasiGudangRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}

	items, total, err := s.repo.ListGudang(ctx,page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMaps(ctx, items)
	return dto.ToFarmasiGudangListResponse(items, creatorsMap, updatersMap), total, nil
}


// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateGudang(ctx context.Context,id int64, req *dto.UpdateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	can, err := s.canUpdateFarmasiGudang(ctx,actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah FarmasiGudang.", nil)
	}

	m, err := s.repo.GetGudangByID(ctx,id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("FarmasiGudang tidak ditemukan")
	}
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Description != nil {
		m.Description = req.Description
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateGudang(ctx,m); err != nil {
		return nil, err
	}
	
	creator := s.buildCreator(ctx,m.CreatedBy)
	updater := s.buildCreator(ctx,m.UpdatedBy)

	return dto.ToFarmasiGudangResponse(dto.FarmasiGudangResponseParams{
		FarmasiGudang: m,
		Creator:    creator,
		Updater:    updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteGudang(ctx context.Context,id int64, actor he.AuthContext) error {
	can, err := s.canDeleteFarmasiGudang(ctx,actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus FarmasiGudang.", nil)
	}

	m, err := s.repo.GetGudangByID(ctx,id)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("FarmasiGudang tidak ditemukan")
	}
	return s.repo.DeleteGudang(ctx,id, actor.UserID)
}
