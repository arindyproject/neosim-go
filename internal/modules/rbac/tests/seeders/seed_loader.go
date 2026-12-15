package seeders

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"neosim_go/internal/modules/rbac/models"
)

//go:embed seed_data/permissions.json seed_data/roles.json seed_data/user_assignments.json
var seedDataFS embed.FS

// ─── JSON Schema ───────────────────────────────────────────────────────────────

// FilePermissions = isi permissions.json
type FilePermissions struct {
	Permissions []PermissionSeed `json:"permissions"`
}

// FileRoles = isi roles.json
type FileRoles struct {
	Roles []RoleSeed `json:"roles"`
}

// FileUserAssignments = isi user_assignments.json
type FileUserAssignments struct {
	UserAssignments map[string]UserAssign `json:"user_assignments"`
}

type PermissionSeed struct {
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
}

// Name() → "<resource>:<action>" — dipakai sebagai key map & referensi di roles.json.
func (p PermissionSeed) Name() string {
	return p.Resource + ":" + p.Action
}

type RoleSeed struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description,omitempty"`
	IsSystem    bool     `json:"is_system"`
	Permissions []string `json:"permissions"`
}

type UserAssign struct {
	Roles       string `json:"roles"`       // "all" | "one" | "none"
	Permissions string `json:"permissions"` // "all" | "one" | "none"
}

// SeedData = gabungan setelah dimuat & divalidasi.
type SeedData struct {
	Permissions     []PermissionSeed
	Roles           []RoleSeed
	UserAssignments map[string]UserAssign
}

// ─── Loader ────────────────────────────────────────────────────────────────────

// LoadSeedData memuat permissions.json, roles.json, dan user_assignments.json.
// Base path bisa dioverride lewat env RBAC_SEED_DIR.
// Jika file eksternal tidak ada → fallback ke embedded.
func LoadSeedData() (*SeedData, error) {
	dir := os.Getenv("RBAC_SEED_DIR")
	if dir == "" {
		dir = "internal/modules/rbac/seeders/seed_data"
	}

	permsRaw, err := readSeedFile(dir, "permissions.json")
	if err != nil {
		return nil, err
	}
	rolesRaw, err := readSeedFile(dir, "roles.json")
	if err != nil {
		return nil, err
	}

	var fp FilePermissions
	if err := json.Unmarshal(permsRaw, &fp); err != nil {
		return nil, fmt.Errorf("parse permissions.json: %w", err)
	}

	var fr FileRoles
	if err := json.Unmarshal(rolesRaw, &fr); err != nil {
		return nil, fmt.Errorf("parse roles.json: %w", err)
	}

	// user_assignments.json bersifat opsional
	assignments := map[string]UserAssign{}
	if raw, err := readSeedFile(dir, "user_assignments.json"); err == nil {
		var fa FileUserAssignments
		if err := json.Unmarshal(raw, &fa); err != nil {
			return nil, fmt.Errorf("parse user_assignments.json: %w", err)
		}
		if fa.UserAssignments != nil {
			assignments = fa.UserAssignments
		}
	} else if !os.IsNotExist(err) {
		// error selain "file tidak ada" → kembalikan
		return nil, err
	}

	// default jika user_assignments kosong
	if len(assignments) == 0 {
		assignments = map[string]UserAssign{
			"superadmin":   {Roles: "all", Permissions: "all"},
			"default_user": {Roles: "one", Permissions: "one"},
		}
	}

	data := &SeedData{
		Permissions:     fp.Permissions,
		Roles:           fr.Roles,
		UserAssignments: assignments,
	}

	if err := data.validate(); err != nil {
		return nil, fmt.Errorf("validate seed data: %w", err)
	}

	return data, nil
}

// readSeedFile: coba file eksternal di dir; jika tidak ada → embedded.
func readSeedFile(dir, name string) ([]byte, error) {
	extPath := filepath.Join(dir, name)

	if _, err := os.Stat(extPath); err == nil {
		raw, err := os.ReadFile(filepath.Clean(extPath))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", extPath, err)
		}
		return raw, nil
	}

	// fallback ke embedded
	embeddedPath := "seed_data/" + name
	raw, err := seedDataFS.ReadFile(embeddedPath)
	if err != nil {
		return nil, fmt.Errorf("read embedded %s: %w", embeddedPath, err)
	}
	return raw, nil
}

// ─── Validasi ──────────────────────────────────────────────────────────────────

func (d *SeedData) validate() error {
	// 1) permission unik & field wajib
	seenPerm := make(map[string]bool, len(d.Permissions))
	for i, p := range d.Permissions {
		if strings.TrimSpace(p.Resource) == "" || strings.TrimSpace(p.Action) == "" {
			return fmt.Errorf("permissions[%d]: resource & action wajib diisi", i)
		}
		name := p.Name()
		if seenPerm[name] {
			return fmt.Errorf("permissions[%d]: duplikat %q", i, name)
		}
		seenPerm[name] = true
	}

	// 2) role unik & semua permission referensi valid
	seenRole := make(map[string]bool, len(d.Roles))
	for i, r := range d.Roles {
		if strings.TrimSpace(r.Name) == "" {
			return fmt.Errorf("roles[%d]: name wajib diisi", i)
		}
		if seenRole[r.Name] {
			return fmt.Errorf("roles[%d]: duplikat role %q", i, r.Name)
		}
		seenRole[r.Name] = true

		for _, pn := range r.Permissions {
			if !seenPerm[pn] {
				return fmt.Errorf("roles[%d] (%s): permission %q tidak ada di permissions.json",
					i, r.Name, pn)
			}
		}
	}

	// 3) user_assignments mode valid
	valid := func(v string) bool {
		return v == "all" || v == "one" || v == "none" || v == ""
	}
	for user, ua := range d.UserAssignments {
		if !valid(ua.Roles) {
			return fmt.Errorf("user_assignments[%s].roles: %q tidak valid (all|one|none)", user, ua.Roles)
		}
		if !valid(ua.Permissions) {
			return fmt.Errorf("user_assignments[%s].permissions: %q tidak valid (all|one|none)", user, ua.Permissions)
		}
	}

	return nil
}

// ─── Konversi ke model ─────────────────────────────────────────────────────────

func (p PermissionSeed) BuildPermission() *models.Permission {
	display := p.DisplayName
	if display == "" {
		display = defaultDisplayName(p.Resource, p.Action)
	}

	var desc *string
	if p.Description != "" {
		v := p.Description
		desc = &v
	}

	return &models.Permission{
		Name:        p.Name(),
		DisplayName: display,
		Description: desc,
		Resource:    p.Resource,
		Action:      p.Action,
	}
}

func (r RoleSeed) BuildRole() *models.Role {
	var desc *string
	if r.Description != "" {
		v := r.Description
		desc = &v
	}
	return &models.Role{
		Name:        r.Name,
		DisplayName: r.DisplayName,
		Description: desc,
		IsSystem:    r.IsSystem,
	}
}

func defaultDisplayName(resource, action string) string {
	switch action {
	case "read":
		return "Read " + resource
	case "write":
		return "Write " + resource
	case "update":
		return "Update " + resource
	case "delete":
		return "Delete " + resource
	case "manage":
		return "All permissions for " + resource
	default:
		return strings.Title(action) + " " + resource
	}
}
