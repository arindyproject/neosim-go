package services

import (
	"context"
	rbacMiddlewares "neosim_go/internal/modules/rbac/middlewares"
	he "neosim_go/internal/shared/httputil"
)

// ── canRead ───────────────────────────────────────────────────────────────────
func (s *service) canReadKepegawaianPendidikan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:read"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canCreate ─────────────────────────────────────────────────────────────────
func (s *service) canCreateKepegawaianPendidikan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:create"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canUpdate ─────────────────────────────────────────────────────────────────
func (s *service) canUpdateKepegawaianPendidikan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:update"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}

// ── canDelete ─────────────────────────────────────────────────────────────────
func (s *service) canDeleteKepegawaianPendidikan(ctx context.Context, actor he.AuthContext) (bool, error) {
	if actor.IsSuperadmin {
		return true, nil
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:delete"); err != nil || has {
		return has, err
	}
	if has, err := rbacMiddlewares.HasPermission(ctx, s.rbacRepo, actor.UserID, "kepegawaian:manage"); err != nil || has {
		return has, err
	}
	return false, nil
}
