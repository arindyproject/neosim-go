package factories

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"neosim_go/internal/modules/rbac/models"
)

var (
	permRng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	permRngMu sync.Mutex
)

type PermissionFactory struct {
	overrides map[string]interface{}
}

func NewPermissionFactory() *PermissionFactory {
	return &PermissionFactory{
		overrides: make(map[string]interface{}),
	}
}

func (f *PermissionFactory) With(field string, value interface{}) *PermissionFactory {
	f.overrides[field] = value
	return f
}

func (f *PermissionFactory) clone() *PermissionFactory {
	nf := NewPermissionFactory()
	for k, v := range f.overrides {
		nf.overrides[k] = v
	}
	return nf
}

func (f *PermissionFactory) Make() *models.Permission {
	permRngMu.Lock()
	idx := permRng.Intn(999999)
	permRngMu.Unlock()

	name := fmt.Sprintf("resource_%d:read", idx)
	displayName := fmt.Sprintf("Read Resource %d", idx)
	resource := fmt.Sprintf("resource_%d", idx)
	action := "read"

	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}
	if v, ok := f.overrides["display_name"]; ok {
		displayName = v.(string)
	}
	if v, ok := f.overrides["resource"]; ok {
		resource = v.(string)
	}
	if v, ok := f.overrides["action"]; ok {
		action = v.(string)
	}

	var description *string
	if v, ok := f.overrides["description"]; ok {
		val := v.(string)
		description = &val
	}

	return &models.Permission{
		Name:        name,
		DisplayName: displayName,
		Description: description,
		Resource:    resource,
		Action:      action,
	}
}

// MakeMany sekarang meneruskan overrides ke setiap item
func (f *PermissionFactory) MakeMany(n int) []*models.Permission {
	items := make([]*models.Permission, n)
	for i := 0; i < n; i++ {
		items[i] = f.clone().Make()
	}
	return items
}

// ─── Helper permission standar ────────────────────────────────────────────────

func makePermission(resourceName, action, displayVerb string) *models.Permission {
	return &models.Permission{
		Name:        fmt.Sprintf("%s:%s", resourceName, action),
		DisplayName: fmt.Sprintf("%s %s", displayVerb, resourceName),
		Description: nil,
		Resource:    resourceName,
		Action:      action,
	}
}

func MakeUserReadPermission(resourceName string) *models.Permission {
	return makePermission(resourceName, "read", "Read")
}

func MakeUserWritePermission(resourceName string) *models.Permission {
	return makePermission(resourceName, "write", "Write")
}

func MakeUserUpdatePermission(resourceName string) *models.Permission {
	return makePermission(resourceName, "update", "Update")
}

func MakeUserDeletePermission(resourceName string) *models.Permission {
	return makePermission(resourceName, "delete", "Delete")
}

func MakeUserAllPermission(resourceName string) *models.Permission {
	return makePermission(resourceName, "manage", "All permissions for")
}
