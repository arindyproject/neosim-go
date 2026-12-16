package repositories

import (
	"context"
	"errors"
	"time"

	"neosim_go/internal/modules/farmasi/obat/contracts"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"

	"gorm.io/gorm"
	"neosim_go/internal/shared/sorting"
)

// NewObatJenisRepository mengembalikan struct repository yang SAMA
// dengan repository entitas utama, dilihat sebagai contracts.ObatJenisRepository.
// Berguna untuk test ObatJenis yang berdiri sendiri; di production cukup
// pakai repo yang sudah dibuat lewat NewFarmasiObatRepository(db).
func NewObatJenisRepository(db *gorm.DB) contracts.ObatJenisRepository {
	return &repository{db: db}
}

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var ObatJenisSort = sorting.Config{
	Allowed: map[string]string{
		"name":          "name",
		"created_at":    "created_at",
		"updated_at":    "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

// ── Create ────────────────────────────────────────────────────────────────────
func (r *repository) CreateObatJenis(ctx context.Context,m *models.ObatJenis) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetObatJenisByID(ctx context.Context,id int64) (*models.ObatJenis, error) {
	var m models.ObatJenis
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListObatJenis(ctx context.Context,page, pageSize int, filter *dto.FilterObatJenisRequest) ([]models.ObatJenis, int64, error) {
	var items []models.ObatJenis
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ObatJenis{}).Where("deleted_at IS NULL")
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := query.
		Scopes(ObatJenisSort.Scope(filter.SortBy, filter.SortOrder)).
		Offset(offset).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateObatJenis(ctx context.Context,m *models.ObatJenis) error {
	return r.db.WithContext(ctx).Save(m).Error
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteObatJenis(ctx context.Context,id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.ObatJenis{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
	}).Error
}
