package services

import (
	"context"
	"fmt"
	"neosim_go/config"
	menuContracts "neosim_go/internal/modules/menu/menu/contracts"
	"net/http"
	"strings"

	authContracts "neosim_go/internal/modules/auth/contracts"
	"neosim_go/internal/modules/menu/menu/models"
	rbacContracts "neosim_go/internal/modules/rbac/contracts"
	userContracts "neosim_go/internal/modules/users/contracts"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
)

// service adalah satu-satunya struct service untuk sub-module ini.
// Item baru (mode add-item) TIDAK membuat struct service baru — method
// CRUD & permission-nya ditempelkan langsung ke struct ini (mis.
// services/tag_service.go, services/tag_permission.go), dan repo field
// di bawah ini otomatis mencakup method item begitu contracts.Repository
// di-embed dengan interface repository item (lihat contracts/interfaces.go).
type service struct {
	repo     menuContracts.Repository
	rbacRepo rbacContracts.RBACRepository
	authRepo authContracts.AuthRepository
	userRepo userContracts.Repository
	cfg      *config.Config
}

// NewMenuService membuat instance service baru
func NewMenuService(
	repo menuContracts.Repository,
	rbacRepo rbacContracts.RBACRepository,
	authRepo authContracts.AuthRepository,
	userRepo userContracts.Repository,
	cfg *config.Config,
) menuContracts.Service {
	return &service{
		repo:     repo,
		rbacRepo: rbacRepo,
		authRepo: authRepo,
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// buildCreator mengambil data creator user
func (s *service) buildCreator(ctx context.Context, createdBy *int64) *he.UserData {
	if createdBy == nil {
		return nil
	}
	creator, err := s.userRepo.GetByID(ctx, *createdBy)
	if err != nil || creator == nil {
		return nil
	}
	return &he.UserData{
		ID:       creator.ID,
		Username: creator.Username,
		Name:     creator.Name,
	}
}

// ── helper: build creator/updater maps ───────────────────────────────────────
func (s *service) buildAuditMaps(ctx context.Context, items []models.Menu) (map[int64]*he.UserData, map[int64]*he.UserData) {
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

// validateRoles memastikan semua role di `names` ada di DB.
// Error menyebutkan nama role yang TIDAK ditemukan.
func (s *service) validateRoles(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}

	unique := uniqueStrings(names)

	found, err := s.rbacRepo.GetRolesByNames(ctx, unique)
	if err != nil {
		return appErrors.Wrap(http.StatusInternalServerError, "gagal cek role", err)
	}

	existing := make(map[string]struct{}, len(found))
	for _, r := range found {
		existing[r.Name] = struct{}{}
	}

	var missing []string
	for _, n := range unique {
		if _, ok := existing[n]; !ok {
			missing = append(missing, n)
		}
	}

	if len(missing) > 0 {
		return appErrors.BadRequest(
			fmt.Sprintf("Role tidak ditemukan: %s", strings.Join(missing, ", ")),
		)
	}
	return nil
}

// validatePermissions memastikan semua permission di `names` ada di DB.
func (s *service) validatePermissions(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}

	unique := uniqueStrings(names)

	found, err := s.rbacRepo.GetPermissionsByNames(ctx, unique)
	if err != nil {
		return appErrors.Wrap(http.StatusInternalServerError, "gagal cek permission", err)
	}

	existing := make(map[string]struct{}, len(found))
	for _, p := range found {
		existing[p.Name] = struct{}{}
	}

	var missing []string
	for _, n := range unique {
		if _, ok := existing[n]; !ok {
			missing = append(missing, n)
		}
	}

	if len(missing) > 0 {
		return appErrors.BadRequest(
			fmt.Sprintf("Permission tidak ditemukan: %s", strings.Join(missing, ", ")),
		)
	}
	return nil
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
