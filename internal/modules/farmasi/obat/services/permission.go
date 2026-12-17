package services

import (
	"context"
	rbacMiddlewares "neosim_go/internal/modules/rbac/middlewares"
	he "neosim_go/internal/shared/httputil"
)

// ── canRead ───────────────────────────────────────────────────────────────────
func (s *service) canReadFarmasiObat(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:read"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canCreate ─────────────────────────────────────────────────────────────────
func (s *service) canCreateFarmasiObat(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:create"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canUpdate ─────────────────────────────────────────────────────────────────
func (s *service) canUpdateFarmasiObat(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:update"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canDelete ─────────────────────────────────────────────────────────────────
func (s *service) canDeleteFarmasiObat(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:delete"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}
