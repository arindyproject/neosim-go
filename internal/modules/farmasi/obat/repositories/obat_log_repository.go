package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"neosim_go/internal/modules/farmasi/obat/contracts"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"

	"neosim_go/internal/shared/sorting"

	"neosim_go/internal/modules/farmasi/obat/helpers"

	"gorm.io/gorm"
)

// NewObatLogRepository mengembalikan struct repository yang SAMA
// dengan repository entitas utama, dilihat sebagai contracts.ObatLogRepository.
// Berguna untuk test ObatLog yang berdiri sendiri; di production cukup
// pakai repo yang sudah dibuat lewat NewFarmasiObatRepository(db).
func NewObatLogRepository(db *gorm.DB) contracts.ObatLogRepository {
	return &repository{db: db}
}

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var ObatLogSort = sorting.Config{
	Allowed: map[string]string{
		"name":       "name",
		"created_at": "created_at",
		"updated_at": "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

// ── Write ────────────────────────────────────────────────────────────────────
// writeObatLog wajib dipanggil dengan tx yang sama dengan perubahan obat.
func writeObatLog(tx *gorm.DB, obatID, userID int64, aksi string, ket *string, changes helpers.Changes) error {
	raw, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	return tx.Create(&models.ObatLog{
		ObatID:     obatID,
		Aksi:       aksi,
		Changes:    raw,
		Keterangan: ket,
		CreatedBy:  &userID,
	}).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetObatLogByID(ctx context.Context, id int64) (*models.ObatLog, error) {
	var m models.ObatLog
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListObatLog(ctx context.Context, page, pageSize int, filter *dto.FilterObatLogRequest) ([]models.ObatLog, int64, error) {
	var items []models.ObatLog
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ObatLog{})

	if filter.ObatID > 0 {
		query = query.Where("obat_id = ?", filter.ObatID)
	}
	if filter.Aksi != "" {
		query = query.Where("aksi = ?", filter.Aksi)
	}
	if filter.Field != "" {
		query = query.Where("jsonb_exists(changes, ?)", filter.Field)
	}
	if filter.StartDate != "" {
		start, err := time.ParseInLocation(time.DateOnly, filter.StartDate, time.Local)
		if err != nil {
			return nil, 0, fmt.Errorf("start_date tidak valid: %w", err)
		}
		query = query.Where("created_at >= ?", start)
	}
	if filter.EndDate != "" {
		end, err := time.ParseInLocation(time.DateOnly, filter.EndDate, time.Local)
		if err != nil {
			return nil, 0, fmt.Errorf("end_date tidak valid: %w", err)
		}
		query = query.Where("created_at < ?", end.AddDate(0, 0, 1))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.
		Scopes(ObatLogSort.Scope("created_at", filter.SortOrder)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteObatLog(ctx context.Context, id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.ObatLog{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
		}).Error
}
