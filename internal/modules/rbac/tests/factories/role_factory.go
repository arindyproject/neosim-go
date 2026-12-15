package factories

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"neosim_go/internal/modules/rbac/models"
)

var (
	roleRng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	roleRngMu sync.Mutex
)

type RoleFactory struct {
	overrides map[string]interface{}
}

func NewRoleFactory() *RoleFactory {
	return &RoleFactory{overrides: make(map[string]interface{})}
}

func (f *RoleFactory) With(field string, value interface{}) *RoleFactory {
	f.overrides[field] = value
	return f
}

func (f *RoleFactory) clone() *RoleFactory {
	nf := NewRoleFactory()
	for k, v := range f.overrides {
		nf.overrides[k] = v
	}
	return nf
}

func (f *RoleFactory) Make() *models.Role {
	roleRngMu.Lock()
	idx := roleRng.Intn(999999)
	roleRngMu.Unlock()

	name := fmt.Sprintf("role_%d", idx)
	displayName := fmt.Sprintf("Role %d", idx)

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}
	if v, ok := f.overrides["display_name"]; ok {
		displayName = v.(string)
	}

	var description *string
	if v, ok := f.overrides["description"]; ok {
		val := v.(string)
		description = &val
	}

	isSystem := false
	if v, ok := f.overrides["is_system"]; ok {
		isSystem = v.(bool)
	}

	return &models.Role{
		Name:        name,
		DisplayName: displayName,
		Description: description,
		IsSystem:    isSystem,
	}
}

func (f *RoleFactory) MakeMany(n int) []*models.Role {
	items := make([]*models.Role, n)
	for i := 0; i < n; i++ {
		items[i] = f.clone().Make()
	}
	return items
}

// ─── Role standar ─────────────────────────────────────────────────────────────

func makeSystemRole(name, displayName string) *models.Role {
	return &models.Role{
		Name:        name,
		DisplayName: displayName,
		IsSystem:    true,
	}
}

func MakeSuperuserRole() *models.Role { return makeSystemRole("superuser", "Superuser") }
func MakeAdminRole() *models.Role     { return makeSystemRole("admin", "Administrator") }
func MakeUserRole() *models.Role      { return makeSystemRole("user", "User") }
func MakeGuestRole() *models.Role     { return makeSystemRole("guest", "Guest") }

func makeRoleWithPermissions(base *models.Role, perms []models.Permission) *models.Role {
	base.Permissions = perms
	return base
}

func MakeSuperuserRoleWithPermissions(perms []models.Permission) *models.Role {
	return makeRoleWithPermissions(MakeSuperuserRole(), perms)
}
func MakeAdminRoleWithPermissions(perms []models.Permission) *models.Role {
	return makeRoleWithPermissions(MakeAdminRole(), perms)
}
func MakeUserRoleWithPermissions(perms []models.Permission) *models.Role {
	return makeRoleWithPermissions(MakeUserRole(), perms)
}
func MakeGuestRoleWithPermissions(perms []models.Permission) *models.Role {
	return makeRoleWithPermissions(MakeGuestRole(), perms)
}
