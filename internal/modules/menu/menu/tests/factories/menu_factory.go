package factories

import (
	"fmt"
	"math/rand"
	"time"

	"neosim_go/internal/modules/menu/menu/models"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// MenuFactory membuat data Menu untuk testing/seeding
type MenuFactory struct {
	overrides map[string]interface{}
}

func NewMenuFactory() *MenuFactory {
	return &MenuFactory{overrides: make(map[string]interface{})}
}

func (f *MenuFactory) With(field string, value interface{}) *MenuFactory {
	f.overrides[field] = value
	return f
}

func (f *MenuFactory) Make() *models.Menu {
	idx := rng.Intn(999999)

	// ── default values ────────────────────────────────────────────
	name := fmt.Sprintf("Menu %d", idx)
	link := fmt.Sprintf("/menu-%d", idx)
	icon := "fas fa-circle"
	order := rng.Intn(100)
	isActive := true
	roles := models.JSONSlice{"admin"}
	permissions := models.JSONSlice{fmt.Sprintf("menu.view.%d", idx)}

	createdBy := int64(rng.Intn(99) + 1)
	updatedBy := int64(rng.Intn(99) + 1)

	// ── apply overrides ───────────────────────────────────────────
	if v, ok := f.overrides["name"]; ok {
		name = v.(string)
	}
	if v, ok := f.overrides["link"]; ok {
		link = v.(string)
	}
	if v, ok := f.overrides["icon"]; ok {
		icon = v.(string)
	}
	if v, ok := f.overrides["order"]; ok {
		order = v.(int)
	}
	if v, ok := f.overrides["is_active"]; ok {
		isActive = v.(bool)
	}
	if v, ok := f.overrides["roles"]; ok {
		roles = v.(models.JSONSlice)
	}
	if v, ok := f.overrides["permissions"]; ok {
		permissions = v.(models.JSONSlice)
	}
	if v, ok := f.overrides["created_by"]; ok {
		createdBy = v.(int64)
	}
	if v, ok := f.overrides["updated_by"]; ok {
		updatedBy = v.(int64)
	}

	// parent_id & nullable fields pakai pointer
	var parentID *int64
	if v, ok := f.overrides["parent_id"]; ok {
		switch p := v.(type) {
		case int64:
			parentID = &p
		case *int64:
			parentID = p
		case nil:
			parentID = nil
		}
	}

	return &models.Menu{
		Name:        name,
		Link:        &link,
		Icon:        &icon,
		Roles:       roles,
		Permissions: permissions,
		ParentID:    parentID,
		Order:       order,
		IsActive:    isActive,
		CreatedBy:   &createdBy,
		UpdatedBy:   &updatedBy,
	}
}

func (f *MenuFactory) MakeMany(count int) []*models.Menu {
	items := make([]*models.Menu, count)
	for i := 0; i < count; i++ {
		items[i] = NewMenuFactory().Make()
	}
	return items
}
