package services

import (
	"context"
	rbacMiddlewares "neosim_go/internal/modules/rbac/middlewares"
	he "neosim_go/internal/shared/httputil"
)

// ── CanRead ───────────────────────────────────────────────────────────────────
func (s *service) canReadObatGolongan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:read"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canCreate ─────────────────────────────────────────────────────────────────
func (s *service) canCreateObatGolongan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:create"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canUpdate ─────────────────────────────────────────────────────────────────
func (s *service) canUpdateObatGolongan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:update"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canDelete ─────────────────────────────────────────────────────────────────
func (s *service) canDeleteObatGolongan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:delete"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "Farmasi Obat Attributes:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}
