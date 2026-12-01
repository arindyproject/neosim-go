package services

import (
	"context"
	"net/http"
	"strings"
	"time"

	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/modules/menu/menu/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

// ── Create ────────────────────────────────────────────────────────────────────
func (s *service) CreateMenu(ctx context.Context, req *dto.CreateMenuRequest, actor he.AuthContext) (*dto.MenuResponse, error) {
	can, err := s.canCreateMenu(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat Menu baru.", nil)
	}

	// Validasi parent_id (jika diisi, harus ada)
	if req.ParentID != nil {
		parent, err := s.repo.GetMenuByID(ctx, *req.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, appErrors.Wrap(http.StatusBadRequest, "Parent menu tidak ditemukan", nil)
		}
	}

	// ── Validasi RBAC ──────────────────────────────────────
	if err := s.validateRoles(ctx, req.Roles); err != nil {
		return nil, err
	}
	if err := s.validatePermissions(ctx, req.Permissions); err != nil {
		return nil, err
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	m := &models.Menu{
		Name:        req.Name,
		Link:        req.Link,
		Icon:        req.Icon,
		Roles:       models.JSONSlice(req.Roles),
		Permissions: models.JSONSlice(req.Permissions),
		ParentID:    req.ParentID,
		Order:       req.Order,
		IsActive:    isActive,
		CreatedBy:   &actor.UserID,
		UpdatedBy:   &actor.UserID,
	}
	if err := s.repo.CreateMenu(ctx, m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx, m.CreatedBy)

	return dto.ToMenuResponse(dto.MenuResponseParams{
		Menu:    m,
		Creator: creator,
		Updater: creator,
	}), nil
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetMenuByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.MenuResponse, error) {
	can, err := s.canReadMenu(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk Melihat Menu.", nil)
	}

	m, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "Menu tidak ditemukan", nil)
	}

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToMenuResponse(dto.MenuResponseParams{
		Menu:    m,
		Creator: creator,
		Updater: updater,
	}), nil
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (s *service) ListMenuSelect(ctx context.Context, search string, actor he.AuthContext) ([]dto.MenuSelectResponse, error) {

	can, err := s.canReadMenu(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar Menu.", nil)
	}

	items, err := s.repo.ListSelectMenu(ctx, search)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, appErrors.Wrap(http.StatusNotFound, "data tipe tidak ditemukan", nil)
	}

	res := dto.ToMenuSelectResponse(items)

	return res, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListMenu(ctx context.Context, page, pageSize int, filter *dto.FilterMenuRequest, actor he.AuthContext) ([]dto.MenuResponse, int64, error) {
	can, err := s.canReadMenu(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar Menu.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	// Normalisasi filter & sorting (filter bisa nil kalau dipanggil dari tempat lain)
	if filter == nil {
		filter = &dto.FilterMenuRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = "asc"
	}

	items, total, err := s.repo.ListMenu(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMaps(ctx, items)
	return dto.ToMenuListResponse(items, creatorsMap, updatersMap), total, nil
}

// ── ListTree ──────────────────────────────────────────────────────────────────
func (s *service) ListMenuTree(ctx context.Context, filter *dto.FilterMenuRequest, actor he.AuthContext) ([]*dto.MenuTreeResponse, error) {
	can, err := s.canReadMenu(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar Menu.", nil)
	}

	if filter == nil {
		filter = &dto.FilterMenuRequest{}
	}
	// Tree tidak butuh pagination — ambil semua (atau batasi kalau perlu).
	// Kita panggil ListMenu dengan pageSize besar & tanpa parent filter.
	treeFilter := *filter
	treeFilter.ParentID = nil // tree butuh semua node, jangan filter parent

	items, _, err := s.repo.ListMenu(ctx, 1, 10000, &treeFilter)
	if err != nil {
		return nil, err
	}

	return dto.ToMenuTreeResponse(items), nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateMenu(ctx context.Context, id int64, req *dto.UpdateMenuRequest, actor he.AuthContext) (*dto.MenuResponse, error) {
	can, err := s.canUpdateMenu(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah Menu.", nil)
	}

	m, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, appErrors.Wrap(http.StatusNotFound, "Menu tidak ditemukan", nil)
	}

	// ── Validasi parent_id ────────────────────────────────
	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, appErrors.Wrap(http.StatusBadRequest,
				"Parent menu tidak boleh dirinya sendiri", nil)
		}
		parent, err := s.repo.GetMenuByID(ctx, *req.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, appErrors.Wrap(http.StatusBadRequest, "Parent menu tidak ditemukan", nil)
		}
		m.ParentID = req.ParentID
	}

	// ── Validasi RBAC (sama seperti di Create) ────────────
	if req.Roles != nil {
		if err := s.validateRoles(ctx, *req.Roles); err != nil {
			return nil, err
		}
	}
	if req.Permissions != nil {
		if err := s.validatePermissions(ctx, *req.Permissions); err != nil {
			return nil, err
		}
	}

	// ── Assign field (partial update) ─────────────────────
	if req.Name != nil {
		m.Name = *req.Name
	}
	if req.Link != nil {
		m.Link = req.Link
	}
	if req.Icon != nil {
		m.Icon = req.Icon
	}
	if req.Roles != nil {
		m.Roles = models.JSONSlice(*req.Roles)
	}
	if req.Permissions != nil {
		m.Permissions = models.JSONSlice(*req.Permissions)
	}
	if req.Order != nil {
		m.Order = *req.Order
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}
	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	if err := s.repo.UpdateMenu(ctx, m); err != nil {
		return nil, err
	}

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToMenuResponse(dto.MenuResponseParams{
		Menu:    m,
		Creator: creator,
		Updater: updater,
	}), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteMenu(ctx context.Context, id int64, actor he.AuthContext) error {
	can, err := s.canDeleteMenu(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses")
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus Menu.", nil)
	}

	m, err := s.repo.GetMenuByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return appErrors.Wrap(http.StatusNotFound, "Menu tidak ditemukan", nil)
	}

	// ✅ Cek children — kalau ada, TOLAK dan JANGAN panggil DeleteMenu
	hasChildren, err := s.repo.HasChildren(ctx, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return appErrors.Wrap(http.StatusConflict,
			"Menu masih memiliki sub-menu, hapus sub-menu terlebih dahulu", nil)
	}

	return s.repo.DeleteMenu(ctx, id, actor.UserID)
}
