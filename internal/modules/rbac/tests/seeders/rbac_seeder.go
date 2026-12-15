package seeders

import (
	"log"
	"sort"

	"neosim_go/internal/modules/rbac/models"
	userModels "neosim_go/internal/modules/users/models"

	"gorm.io/gorm"
)

type RBACSeeder struct {
	db   *gorm.DB
	data *SeedData
}

func NewRBACSeeder(db *gorm.DB) *RBACSeeder {
	return &RBACSeeder{db: db}
}

// ─── PUBLIC METHODS ────────────────────────────────────────────────────────────

func (s *RBACSeeder) Run() error {
	log.Println("🌱 Seeding RBAC...")

	data, err := LoadSeedData()
	if err != nil {
		return err
	}
	s.data = data

	perms, err := s.seedPermissions()
	if err != nil {
		return err
	}

	roles, err := s.seedRoles()
	if err != nil {
		return err
	}

	if err := s.assignPermissionsToRoles(perms, roles); err != nil {
		return err
	}

	if err := s.assignToUsers(perms, roles); err != nil {
		return err
	}

	log.Println("✅ RBAC seeding selesai!")
	return nil
}

func (s *RBACSeeder) Fresh() error {
	log.Println("🗑️  Reset data RBAC...")

	tables := []string{
		"user_permissions",
		"user_roles",
		"role_permissions",
		"roles",
		"permissions",
	}
	for _, t := range tables {
		if err := s.db.Exec("DELETE FROM " + t).Error; err != nil {
			return err
		}
	}

	for _, seq := range []string{
		"user_permissions_id_seq",
		"user_roles_id_seq",
		"role_permissions_id_seq",
		"roles_id_seq",
		"permissions_id_seq",
	} {
		s.db.Exec("ALTER SEQUENCE " + seq + " RESTART WITH 1")
	}

	log.Println("✅ Data RBAC direset.")
	return s.Run()
}

// ─── PERMISSIONS (dari JSON) ───────────────────────────────────────────────────

func (s *RBACSeeder) seedPermissions() (map[string]*models.Permission, error) {
	log.Printf("   🔑 Seeding %d permissions dari JSON...", len(s.data.Permissions))

	result := make(map[string]*models.Permission, len(s.data.Permissions))

	for _, seed := range s.data.Permissions {
		perm := seed.BuildPermission()

		var existing models.Permission
		err := s.db.Where("name = ?", perm.Name).First(&existing).Error
		if err == nil {
			log.Printf("   ⏭️  Permission '%s' sudah ada", perm.Name)
			result[perm.Name] = &existing
			continue
		}

		if err := s.db.Create(perm).Error; err != nil {
			return nil, err
		}
		log.Printf("   ✅ Permission '%s' dibuat", perm.Name)
		result[perm.Name] = perm
	}

	return result, nil
}

// ─── ROLES (dari JSON) ─────────────────────────────────────────────────────────

func (s *RBACSeeder) seedRoles() (map[string]*models.Role, error) {
	log.Printf("   👥 Seeding %d roles dari JSON...", len(s.data.Roles))

	result := make(map[string]*models.Role, len(s.data.Roles))

	for _, seed := range s.data.Roles {
		role := seed.BuildRole()

		var existing models.Role
		err := s.db.Where("name = ?", role.Name).First(&existing).Error
		if err == nil {
			log.Printf("   ⏭️  Role '%s' sudah ada", role.Name)
			result[role.Name] = &existing
			continue
		}

		if err := s.db.Create(role).Error; err != nil {
			return nil, err
		}
		log.Printf("   ✅ Role '%s' dibuat", role.Name)
		result[role.Name] = role
	}

	return result, nil
}

// ─── ASSIGN permission → role (dari JSON) ──────────────────────────────────────

func (s *RBACSeeder) assignPermissionsToRoles(
	perms map[string]*models.Permission,
	roles map[string]*models.Role,
) error {
	log.Println("   🔗 Assign permissions ke roles...")

	for _, roleSeed := range s.data.Roles {
		role, ok := roles[roleSeed.Name]
		if !ok {
			log.Printf("   ⚠️  Role '%s' tidak ditemukan, skip", roleSeed.Name)
			continue
		}

		for _, permName := range roleSeed.Permissions {
			perm, ok := perms[permName]
			if !ok {
				log.Printf("   ⚠️  Permission '%s' tidak ditemukan, skip", permName)
				continue
			}

			var count int64
			if err := s.db.Model(&models.RolePermission{}).
				Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				continue
			}

			if err := s.db.Create(&models.RolePermission{
				RoleID:       role.ID,
				PermissionID: perm.ID,
			}).Error; err != nil {
				return err
			}
			log.Printf("   ✅ %s -> %s", role.Name, perm.Name)
		}
	}

	return nil
}

// ─── ASSIGN role + permission → user (dari JSON) ──────────────────────────────

func (s *RBACSeeder) assignToUsers(
	perms map[string]*models.Permission,
	roles map[string]*models.Role,
) error {
	log.Println("   🔗 Assign roles & permissions ke users...")

	roleList := sortedRoles(roles)
	permList := sortedPermissions(perms)

	// 1) aturan khusus dari JSON (mis. superadmin)
	for username, ua := range s.data.UserAssignments {
		var user userModels.User
		if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
			log.Printf("   ⚠️  user '%s' tidak ditemukan, skip", username)
			continue
		}
		if err := s.applyAssignment(user, ua, roleList, permList, true); err != nil {
			return err
		}
	}

	// 2) user lain pakai default_user rule
	defaultRule, hasDefault := s.data.UserAssignments["default_user"]
	if !hasDefault {
		defaultRule = UserAssign{Roles: "one", Permissions: "one"}
	}

	users := []userModels.User{}
	if err := s.db.Find(&users).Error; err != nil {
		log.Printf("   ⚠️  Gagal mengambil users: %v", err)
		return nil
	}

	for _, user := range users {
		if _, special := s.data.UserAssignments[user.Username]; special {
			continue // sudah di-handle di langkah 1
		}
		if err := s.applyAssignment(user, defaultRule, roleList, permList, true); err != nil {
			return err
		}
	}

	return nil
}

func (s *RBACSeeder) applyAssignment(
	user userModels.User,
	rule UserAssign,
	roleList []*models.Role,
	permList []*models.Permission,
	granted bool,
) error {
	// ── Roles ──
	switch rule.Roles {
	case "all":
		for _, r := range roleList {
			if err := s.grantRole(user.ID, r.ID); err != nil {
				return err
			}
			log.Printf("   ✅ User '%s' → role '%s'", user.Username, r.Name)
		}
	case "one":
		if len(roleList) > 0 {
			r := roleList[int(user.ID)%len(roleList)]
			if err := s.grantRole(user.ID, r.ID); err != nil {
				return err
			}
			log.Printf("   ✅ User '%s' → role '%s'", user.Username, r.Name)
		}
	case "none", "":
		// skip
	}

	// ── Permissions ──
	switch rule.Permissions {
	case "all":
		for _, p := range permList {
			if err := s.grantPermission(user.ID, p.ID, granted); err != nil {
				return err
			}
			log.Printf("   ✅ User '%s' → perm '%s'", user.Username, p.Name)
		}
	case "one":
		if len(permList) > 0 {
			p := permList[int(user.ID)%len(permList)]
			if err := s.grantPermission(user.ID, p.ID, granted); err != nil {
				return err
			}
			log.Printf("   ✅ User '%s' → perm '%s'", user.Username, p.Name)
		}
	case "none", "":
		// skip
	}

	return nil
}

// ─── HELPERS ───────────────────────────────────────────────────────────────────

func (s *RBACSeeder) grantRole(userID, roleID int64) error {
	var count int64
	if err := s.db.Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return s.db.Create(&models.UserRole{UserID: userID, RoleID: roleID}).Error
}

func (s *RBACSeeder) grantPermission(userID, permID int64, granted bool) error {
	var count int64
	if err := s.db.Model(&models.UserPermission{}).
		Where("user_id = ? AND permission_id = ?", userID, permID).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return s.db.Create(&models.UserPermission{
		UserID:       userID,
		PermissionID: permID,
		IsGranted:    granted,
	}).Error
}

func sortedRoles(m map[string]*models.Role) []*models.Role {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*models.Role, 0, len(m))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}

func sortedPermissions(m map[string]*models.Permission) []*models.Permission {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]*models.Permission, 0, len(m))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}
