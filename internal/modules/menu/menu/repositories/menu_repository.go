package repositories

import (
	"context"
	"errors"
	"time"

	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/modules/menu/menu/models"

	"gorm.io/gorm"

	"neosim_go/internal/shared/sorting"
)

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
// CATATAN: "order" adalah reserved keyword di PostgreSQL/MySQL → perlu di-quote.
var MenuSort = sorting.Config{
	Allowed: map[string]string{
		"name":       "name",
		"order":      "order",
		"is_active":  "is_active",
		"created_at": "created_at",
		"updated_at": "updated_at",
	},
	DefaultColumn: "name", // menu biasanya diurutkan berdasarkan urutan tampil
	DefaultDesc:   false,
	TieBreaker:    "id",
}

// ── Create ────────────────────────────────────────────────────────────────────
func (r *repository) CreateMenu(ctx context.Context, m *models.Menu) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetMenuByID(ctx context.Context, id int64) (*models.Menu, error) {
	var m models.Menu
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (r *repository) ListSelectMenu(ctx context.Context, search string) ([]models.Menu, error) {
	var items []models.Menu

	query := r.db.WithContext(ctx).Model(&models.Menu{}).
		Select("id, name").
		Where("menus.deleted_at IS NULL")

	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	if err := query.Order("name ASC").Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListMenu(ctx context.Context, page, pageSize int, filter *dto.FilterMenuRequest) ([]models.Menu, int64, error) {
	var items []models.Menu
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Menu{}).Where("deleted_at IS NULL")

	// Filter by name (search)
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	// Filter by is_active
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	// Filter by parent_id
	//   - nil    → tidak filter (semua)
	//   - 0      → hanya root (parent_id IS NULL)
	//   - >0     → children dari parent tertentu
	// Sesuaikan dengan kebutuhan; di sini saya buat: nil = semua, 0 = root, >0 = spesifik parent.
	if filter.ParentID != nil {
		if *filter.ParentID == 0 {
			query = query.Where("parent_id IS NULL")
		} else {
			query = query.Where("parent_id = ?", *filter.ParentID)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.
		Scopes(MenuSort.Scope(filter.SortBy, filter.SortOrder)).
		Offset(offset).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ── ListAll (untuk tree) ──────────────────────────────────────────────────────
func (r *repository) ListMenuAll(ctx context.Context, filter *dto.FilterMenuRequest) ([]models.Menu, error) {
	var items []models.Menu

	query := r.db.WithContext(ctx).Model(&models.Menu{}).Where("deleted_at IS NULL")

	if filter != nil {
		if filter.Name != "" {
			query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		// ParentID sengaja diabaikan untuk tree (butuh semua node)
	}

	if err := query.
		Order("parent_id NULLS FIRST, \"order\" ASC, name ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateMenu(ctx context.Context, m *models.Menu) error {
	return r.db.WithContext(ctx).Save(m).Error
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteMenu(ctx context.Context, id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.Menu{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
		}).Error
}

// ── HasChildren ───────────────────────────────────────────────────────────────
func (r *repository) HasChildren(ctx context.Context, id int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Menu{}).
		Where("parent_id = ? AND deleted_at IS NULL", id).
		Count(&count).Error
	return count > 0, err
}
