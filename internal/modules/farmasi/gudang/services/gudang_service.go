package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"

	"github.com/jackc/pgx/v5/pgconn"
)

var errGudangNotFound = appErrors.Wrap(http.StatusNotFound, "Gudang tidak ditemukan", nil)

// ── Create ──
func (s *service) CreateGudang(ctx context.Context, req *dto.CreateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canCreateFarmasiGudang, "membuat"); err != nil {
		return nil, err
	}

	code, name := strings.TrimSpace(req.Code), strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		return nil, appErrors.Wrap(http.StatusUnprocessableEntity, "Kode dan nama wajib diisi", nil)
	}
	satusehatID := trimPtr(req.SatusehatLocationID)

	if err := s.ensureGudangNotDuplicate(ctx, dto.DuplicateCriteria{
		Code: code, Name: name, SatusehatLocationID: strPtr(satusehatID),
	}, 0); err != nil {
		return nil, err
	}

	isAktif := true
	if req.IsAktif != nil {
		isAktif = *req.IsAktif
	}

	m := &models.FarmasiGudang{
		Code:                code,
		Name:                name,
		Description:         trimPtr(req.Description),
		IsAktif:             &isAktif,
		SatusehatLocationID: satusehatID,
		CreatedBy:           &actor.UserID,
		UpdatedBy:           &actor.UserID,
	}
	if err := s.repo.CreateGudang(ctx, m); err != nil {
		return nil, translateGudangDBError(err)
	}
	s.cache.InvalidateList(context.Background(), cachePrefixGudangSelectList)
	return s.gudangResponse(ctx, m), nil
}

// ── Read ──
func (s *service) GetGudangByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canReadFarmasiGudang, "melihat"); err != nil {
		return nil, err
	}
	m, err := s.findGudang(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.gudangResponse(ctx, m), nil
}

// ── Cek Duplikat ──
func (s *service) CheckDuplicateGudang(ctx context.Context, criteria dto.DuplicateCriteria, excludeID int64, actor he.AuthContext) ([]dto.DuplicateMatch, error) {
	if err := s.authorizeGudang(ctx, actor, s.canReadFarmasiGudang, "melihat"); err != nil {
		return nil, err
	}
	criteria.Code = strings.TrimSpace(criteria.Code)
	criteria.Name = strings.TrimSpace(criteria.Name)
	criteria.SatusehatLocationID = strings.TrimSpace(criteria.SatusehatLocationID)
	return s.repo.FindGudangDuplicates(ctx, criteria, excludeID)
}

func (s *service) GetGudangByCode(ctx context.Context, code string, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canReadFarmasiGudang, "melihat"); err != nil {
		return nil, err
	}
	m, err := s.repo.GetGudangByCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errGudangNotFound
	}
	return s.gudangResponse(ctx, m), nil
}

func (s *service) ListGudang(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiGudangRequest, actor he.AuthContext) ([]dto.FarmasiGudangResponse, int64, error) {
	if err := s.authorizeGudang(ctx, actor, s.canReadFarmasiGudang, "melihat daftar"); err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}
	if filter == nil {
		filter = &dto.FilterFarmasiGudangRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))

	items, total, err := s.repo.ListGudang(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}
	return dto.ToFarmasiGudangListResponse(items, s.gudangUsers(ctx, items...)), total, nil
}

func (s *service) ListSelectGudang(ctx context.Context, search string, actor he.AuthContext) ([]dto.GudangSelectResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canReadFarmasiGudang, "melihat"); err != nil {
		return nil, err
	}
	key := cacheKeyGudangSelectList(search)
	var cached []dto.GudangSelectResponse
	if s.cache.Get(ctx, key, &cached) {
		return cached, nil
	}
	items, err := s.repo.ListSelectGudang(ctx, search)
	if err != nil {
		return nil, err
	}
	res := dto.ToGudangSelectResponse(items)
	s.cache.SetDefault(ctx, key, res)
	return res, nil
}

// ── Update ──
func (s *service) UpdateGudang(ctx context.Context, id int64, req *dto.UpdateFarmasiGudangRequest, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canUpdateFarmasiGudang, "mengubah"); err != nil {
		return nil, err
	}
	m, err := s.findGudang(ctx, id)
	if err != nil {
		return nil, err
	}

	var dup dto.DuplicateCriteria // hanya nilai yang berubah
	if req.Code != nil {
		v := strings.TrimSpace(*req.Code)
		if v == "" {
			return nil, appErrors.Wrap(http.StatusUnprocessableEntity, "Kode wajib diisi", nil)
		}
		if !strings.EqualFold(v, m.Code) {
			dup.Code = v
		}
		m.Code = v
	}
	if req.Name != nil {
		v := strings.TrimSpace(*req.Name)
		if v == "" {
			return nil, appErrors.Wrap(http.StatusUnprocessableEntity, "Nama wajib diisi", nil)
		}
		if !strings.EqualFold(v, m.Name) {
			dup.Name = v
		}
		m.Name = v
	}
	if req.Description != nil {
		m.Description = trimPtr(req.Description) // "" mengosongkan
	}
	if req.SatusehatLocationID != nil {
		v := trimPtr(req.SatusehatLocationID)
		if !strings.EqualFold(strPtr(v), strPtr(m.SatusehatLocationID)) {
			dup.SatusehatLocationID = strPtr(v)
		}
		m.SatusehatLocationID = v
	}
	if req.IsAktif != nil {
		m.IsAktif = req.IsAktif
	}

	if err := s.ensureGudangNotDuplicate(ctx, dup, id); err != nil {
		return nil, err
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateGudang(ctx, m); err != nil {
		return nil, translateGudangDBError(err)
	}
	s.cache.InvalidateList(context.Background(), cachePrefixGudangSelectList)
	return s.gudangResponse(ctx, m), nil
}

func (s *service) ToggleGudangAktif(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canUpdateFarmasiGudang, "mengubah"); err != nil {
		return nil, err
	}
	if _, err := s.findGudang(ctx, id); err != nil {
		return nil, err
	}
	if err := s.repo.ToggleGudangAktif(ctx, id, actor.UserID); err != nil {
		return nil, err
	}
	s.cache.InvalidateList(context.Background(), cachePrefixGudangSelectList)
	m, err := s.findGudang(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.gudangResponse(ctx, m), nil
}

// ── Delete & Restore ──
func (s *service) DeleteGudang(ctx context.Context, id int64, actor he.AuthContext) error {
	if err := s.authorizeGudang(ctx, actor, s.canDeleteFarmasiGudang, "menghapus"); err != nil {
		return err
	}
	if _, err := s.findGudang(ctx, id); err != nil {
		return err
	}
	if err := s.repo.DeleteGudang(ctx, id, actor.UserID); err != nil {
		return err
	}
	s.cache.InvalidateList(context.Background(), cachePrefixGudangSelectList)
	return nil
}

func (s *service) RestoreGudang(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiGudangResponse, error) {
	if err := s.authorizeGudang(ctx, actor, s.canDeleteFarmasiGudang, "memulihkan"); err != nil {
		return nil, err
	}
	old, err := s.repo.GetDeletedGudangByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return nil, errGudangNotFound
	}
	if err := s.ensureGudangNotDuplicate(ctx, dto.DuplicateCriteria{
		Code: old.Code, Name: old.Name, SatusehatLocationID: strPtr(old.SatusehatLocationID),
	}, id); err != nil {
		return nil, err
	}
	if err := s.repo.RestoreGudang(ctx, id, actor.UserID); err != nil {
		return nil, translateGudangDBError(err)
	}
	s.cache.InvalidateList(context.Background(), cachePrefixGudangSelectList)
	m, err := s.findGudang(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.gudangResponse(ctx, m), nil
}

// ── Helper ──
func (s *service) authorizeGudang(ctx context.Context, actor he.AuthContext,
	check func(context.Context, he.AuthContext) (bool, error), aksi string) error {
	ok, err := check(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !ok {
		return appErrors.Wrap(http.StatusForbidden, "Akses ditolak. Anda tidak memiliki hak akses untuk "+aksi+" gudang.", nil)
	}
	return nil
}

func (s *service) findGudang(ctx context.Context, id int64) (*models.FarmasiGudang, error) {
	m, err := s.repo.GetGudangByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errGudangNotFound
	}
	return m, nil
}

func (s *service) ensureGudangNotDuplicate(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) error {
	matches, err := s.repo.FindGudangDuplicates(ctx, c, excludeID)
	if err != nil {
		return err
	}
	for _, d := range matches {
		if d.Blocking {
			return appErrors.Wrap(http.StatusConflict,
				fmt.Sprintf("%s %q sudah digunakan oleh gudang %s", d.Field, d.Value, d.Name), nil)
		}
	}
	return nil
}

func (s *service) gudangUsers(ctx context.Context, items ...models.FarmasiGudang) map[int64]*he.UserData {
	users, _ := s.buildAuditMaps(ctx, items)
	return users
}

func (s *service) gudangResponse(ctx context.Context, m *models.FarmasiGudang) *dto.FarmasiGudangResponse {
	return dto.ToFarmasiGudangResponse(m, s.gudangUsers(ctx, *m))
}

func translateGudangDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return appErrors.Wrap(http.StatusConflict, "Data gudang sudah digunakan", err)
	}
	return err
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}

func strPtr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
