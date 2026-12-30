package repositories

import (
	"context"
	"errors"
	"time"

	"neosim_go/internal/modules/farmasi/gudang/contracts"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"
	"neosim_go/internal/shared/sorting"
)

// NewMasterTipePembayaranRepository mengembalikan struct repository yang SAMA
// dengan repository entitas utama, dilihat sebagai contracts.MasterTipePembayaranRepository.
// Berguna untuk test MasterTipePembayaran yang berdiri sendiri; di production cukup
// pakai repo yang sudah dibuat lewat NewFarmasiGudangRepository(db).
func NewMasterTipePembayaranRepository(db *gorm.DB) contracts.MasterTipePembayaranRepository {
	return &repository{db: db}
}

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var MasterTipePembayaranSort = sorting.Config{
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
func (r *repository) CreateMasterTipePembayaran(ctx context.Context,m *models.MasterTipePembayaran) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetMasterTipePembayaranByID(ctx context.Context,id int64) (*models.MasterTipePembayaran, error) {
	var m models.MasterTipePembayaran
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListMasterTipePembayaran(ctx context.Context,page, pageSize int, filter *dto.FilterMasterTipePembayaranRequest) ([]models.MasterTipePembayaran, int64, error) {
	var items []models.MasterTipePembayaran
	var total int64

	query := r.db.WithContext(ctx).Model(&models.MasterTipePembayaran{}).Where("deleted_at IS NULL")
	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := query.
		Scopes(MasterTipePembayaranSort.Scope(filter.SortBy, filter.SortOrder)).
		Offset(offset).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateMasterTipePembayaran(ctx context.Context,m *models.MasterTipePembayaran) error {
	return r.db.WithContext(ctx).Save(m).Error
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteMasterTipePembayaran(ctx context.Context,id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.MasterTipePembayaran{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
	}).Error
}
