// dto/menu_response.go
package dto

import (
	"neosim_go/internal/modules/menu/menu/models"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/types"
	"sort"
)

// MenuResponse response untuk single Menu
type MenuResponse struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Link        *string          `json:"link"`
	Icon        *string          `json:"icon"`
	Roles       []string         `json:"roles"`
	Permissions []string         `json:"permissions"`
	ParentID    *int64           `json:"parent_id"`
	Order       int              `json:"order"`
	IsActive    bool             `json:"is_active"`
	CreatedBy   *he.UserData     `json:"created_by"`
	UpdatedBy   *he.UserData     `json:"updated_by"`
	CreatedAt   types.CustomTime `json:"created_at"`
	UpdatedAt   types.CustomTime `json:"updated_at"`
}

type MenuResponseParams struct {
	Menu    *models.Menu
	Creator *he.UserData
	Updater *he.UserData
}

type MenuSelectResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func ToMenuSelectResponse(items []models.Menu) []MenuSelectResponse {
	responses := make([]MenuSelectResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, MenuSelectResponse{
			ID:   item.ID,
			Name: item.Name,
		})
	}
	return responses
}

// ToMenuResponse mengubah model menjadi response
func ToMenuResponse(params MenuResponseParams) *MenuResponse {
	m := params.Menu
	return &MenuResponse{
		ID:          m.ID,
		Name:        m.Name,
		Link:        m.Link,
		Icon:        m.Icon,
		Roles:       []string(m.Roles),
		Permissions: []string(m.Permissions),
		ParentID:    m.ParentID,
		Order:       m.Order,
		IsActive:    m.IsActive,
		CreatedBy:   params.Creator,
		UpdatedBy:   params.Updater,
		CreatedAt:   types.CustomTime(m.CreatedAt),
		UpdatedAt:   types.CustomTime(m.UpdatedAt),
	}
}

// ToMenuListResponse mengubah slice model menjadi slice response
func ToMenuListResponse(
	items []models.Menu,
	creatorsMap map[int64]*he.UserData,
	updatersMap map[int64]*he.UserData,
) []MenuResponse {
	responses := make([]MenuResponse, 0, len(items))

	for _, m := range items {
		var creator, updater *he.UserData

		if creatorsMap != nil && m.CreatedBy != nil {
			creator = creatorsMap[*m.CreatedBy]
		}
		if updatersMap != nil && m.UpdatedBy != nil {
			updater = updatersMap[*m.UpdatedBy]
		}

		responses = append(responses, *ToMenuResponse(MenuResponseParams{
			Menu:    &m,
			Creator: creator,
			Updater: updater,
		}))
	}

	return responses
}

// MenuTreeResponse merepresentasikan menu dalam bentuk tree (parent + children).
type MenuTreeResponse struct {
	ID          int64               `json:"id"`
	Name        string              `json:"name"`
	Link        *string             `json:"link,omitempty"`
	Icon        *string             `json:"icon,omitempty"`
	Roles       []string            `json:"roles,omitempty"`
	Permissions []string            `json:"permissions,omitempty"`
	ParentID    *int64              `json:"parent_id,omitempty"`
	Order       int                 `json:"order"`
	IsActive    bool                `json:"is_active"`
	Children    []*MenuTreeResponse `json:"children,omitempty"`
}

// ToMenuTreeResponse mengubah slice model (flat) menjadi tree.
// Root = node yang ParentID-nya nil atau parent-nya tidak ada di `items`.
func ToMenuTreeResponse(items []models.Menu) []*MenuTreeResponse {
	// 1. map id → node
	nodes := make(map[int64]*MenuTreeResponse, len(items))
	for _, m := range items {
		nodes[m.ID] = &MenuTreeResponse{
			ID:          m.ID,
			Name:        m.Name,
			Link:        m.Link,
			Icon:        m.Icon,
			Roles:       []string(m.Roles),
			Permissions: []string(m.Permissions),
			ParentID:    m.ParentID,
			Order:       m.Order,
			IsActive:    m.IsActive,
			Children:    []*MenuTreeResponse{},
		}
	}

	// 2. sambungkan child ke parent
	var roots []*MenuTreeResponse
	for _, m := range items {
		node := nodes[m.ID]
		if m.ParentID == nil {
			roots = append(roots, node)
			continue
		}
		parent, ok := nodes[*m.ParentID]
		if !ok {
			// parent tidak ada di set (mis. terfilter) → jadikan root
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}

	// 3. sort rekursif berdasarkan Order lalu Name
	var sortTree func(list []*MenuTreeResponse)
	sortTree = func(list []*MenuTreeResponse) {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Order != list[j].Order {
				return list[i].Order < list[j].Order
			}
			return list[i].Name < list[j].Name
		})
		for _, n := range list {
			sortTree(n.Children)
		}
	}
	sortTree(roots)

	return roots
}

// MenuTreeSimpelResponse merepresentasikan menu dalam bentuk tree (parent + children).
type MenuTreeSimpelResponse struct {
	Name string  `json:"name"`
	Link *string `json:"link,omitempty"`
	Icon *string `json:"icon,omitempty"`

	Order    int                       `json:"order"`
	Children []*MenuTreeSimpelResponse `json:"children,omitempty"`
}

// ToMenuTreeResponse mengubah slice model (flat) menjadi tree.
// Root = node yang ParentID-nya nil atau parent-nya tidak ada di `items`.
func ToMenuTreeSimpelResponse(items []models.Menu) []*MenuTreeSimpelResponse {
	// 1. map id → node
	nodes := make(map[int64]*MenuTreeSimpelResponse, len(items))
	for _, m := range items {
		nodes[m.ID] = &MenuTreeSimpelResponse{

			Name:     m.Name,
			Link:     m.Link,
			Icon:     m.Icon,
			Order:    m.Order,
			Children: []*MenuTreeSimpelResponse{},
		}
	}

	// 2. sambungkan child ke parent
	var roots []*MenuTreeSimpelResponse
	for _, m := range items {
		node := nodes[m.ID]
		if m.ParentID == nil {
			roots = append(roots, node)
			continue
		}
		parent, ok := nodes[*m.ParentID]
		if !ok {
			// parent tidak ada di set (mis. terfilter) → jadikan root
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}

	// 3. sort rekursif berdasarkan Order lalu Name
	var sortTree func(list []*MenuTreeSimpelResponse)
	sortTree = func(list []*MenuTreeSimpelResponse) {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Order != list[j].Order {
				return list[i].Order < list[j].Order
			}
			return list[i].Name < list[j].Name
		})
		for _, n := range list {
			sortTree(n.Children)
		}
	}
	sortTree(roots)

	return roots
}

// FilterMenuTreeByRBAC memfilter slice menu (flat) berdasarkan roles & permissions user.
// Aturan:
//   - roles & permissions kosong di menu  → publik, lolos untuk semua user
//   - roles terisi, permissions kosong    → user harus punya salah satu role
//   - roles kosong, permissions terisi    → user harus punya salah satu permission
//   - keduanya terisi                     → salah satu lolos (OR)
//
// Parent yang tidak lolos tapi punya descendant yang lolos AKAN tetap disertakan
// supaya struktur tree tidak patah (ditandai internal, tidak diekspos ke JSON).
func FilterMenuTreeByRBAC(
	items []models.Menu,
	userRoles []string,
	userPermissions []string,
) []models.Menu {
	if len(userRoles) == 0 && len(userPermissions) == 0 {
		// User tanpa role & permission → hanya menu publik
		return filterPublicOnly(items)
	}

	roleSet := make(map[string]struct{}, len(userRoles))
	for _, r := range userRoles {
		roleSet[r] = struct{}{}
	}
	permSet := make(map[string]struct{}, len(userPermissions))
	for _, p := range userPermissions {
		permSet[p] = struct{}{}
	}

	// 1. Tentukan node mana yang "directly allowed"
	allowed := make(map[int64]bool, len(items))
	for _, m := range items {
		allowed[m.ID] = isMenuAllowed(m, roleSet, permSet)
	}

	// 2. Untuk setiap node yang allowed, tandai semua ancestor-nya sebagai "keep"
	//    supaya parent tidak hilang.
	idToMenu := make(map[int64]models.Menu, len(items))
	for _, m := range items {
		idToMenu[m.ID] = m
	}
	keep := make(map[int64]bool, len(items))
	var markAncestors func(id int64)
	markAncestors = func(id int64) {
		if keep[id] {
			return
		}
		keep[id] = true
		m, ok := idToMenu[id]
		if !ok || m.ParentID == nil {
			return
		}
		markAncestors(*m.ParentID)
	}
	for id, ok := range allowed {
		if ok {
			markAncestors(id)
		}
	}

	// 3. Bangun hasil: node yang keep DAN (allowed ATAU punya descendant allowed)
	out := make([]models.Menu, 0, len(keep))
	for _, m := range items {
		if keep[m.ID] {
			out = append(out, m)
		}
	}
	return out
}

func isMenuAllowed(m models.Menu, roleSet, permSet map[string]struct{}) bool {
	hasRoleFilter := len(m.Roles) > 0
	hasPermFilter := len(m.Permissions) > 0

	// Menu publik: tidak ada filter role & permission
	if !hasRoleFilter && !hasPermFilter {
		return true
	}

	// Cek role match
	roleMatch := false
	for _, r := range m.Roles {
		if _, ok := roleSet[r]; ok {
			roleMatch = true
			break
		}
	}

	// Cek permission match
	permMatch := false
	for _, p := range m.Permissions {
		if _, ok := permSet[p]; ok {
			permMatch = true
			break
		}
	}

	// OR: salah satu lolos
	return roleMatch || permMatch
}

func filterPublicOnly(items []models.Menu) []models.Menu {
	out := make([]models.Menu, 0, len(items))
	for _, m := range items {
		if len(m.Roles) == 0 && len(m.Permissions) == 0 {
			out = append(out, m)
		}
	}
	return out
}
