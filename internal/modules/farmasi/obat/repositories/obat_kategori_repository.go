package repositories

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"neosim_go/internal/modules/farmasi/obat/contracts"
	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"

	"neosim_go/internal/shared/sorting"

	"gorm.io/gorm"
)

// NewObatKategoriRepository mengembalikan struct repository yang SAMA
// dengan repository entitas utama, dilihat sebagai contracts.ObatKategoriRepository.
// Berguna untuk test ObatKategori yang berdiri sendiri; di production cukup
// pakai repo yang sudah dibuat lewat NewFarmasiObatRepository(db).
func NewObatKategoriRepository(db *gorm.DB) contracts.ObatKategoriRepository {
	return &repository{db: db}
}

// ObatKategoriSort memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var ObatKategoriSort = sorting.Config{
	Allowed: map[string]string{
		"code":       "code",
		"label":      "label",
		"fhir_code":  "fhir_code",
		"created_at": "created_at",
		"updated_at": "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

// ── Create ────────────────────────────────────────────────────────────────────
func (r *repository) CreateObatKategori(ctx context.Context, m *models.ObatKategori) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetObatKategoriByID(ctx context.Context, id int64) (*models.ObatKategori, error) {
	var m models.ObatKategori
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── GetByCode ─────────────────────────────────────────────────────────────────
func (r *repository) GetObatKategoriByCode(ctx context.Context, code string) (*models.ObatKategori, error) {
	var m models.ObatKategori
	result := r.db.WithContext(ctx).Where("code = ? AND deleted_at IS NULL", code).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── GetByLabel ────────────────────────────────────────────────────────────────
func (r *repository) GetObatKategoriByLabel(ctx context.Context, label string) (*models.ObatKategori, error) {
	var m models.ObatKategori
	result := r.db.WithContext(ctx).Where("label = ? AND deleted_at IS NULL", label).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (r *repository) ListSelectObatKategori(ctx context.Context, search string) ([]models.ObatKategori, error) {
	var items []models.ObatKategori

	query := r.db.WithContext(ctx).Model(&models.ObatKategori{}).
		Select("id, code, label").
		Where("deleted_at IS NULL")

	q := strings.TrimSpace(search)

	if q != "" {
		like := "%" + q + "%"
		query = query.Where("label ILIKE ? OR code ILIKE ?", like, like)
	}

	// limit berlaku untuk search kosong sampai 3 huruf
	if utf8.RuneCountInString(q) <= 3 {
		query = query.Limit(20)
	}

	if err := query.Order("label ASC").Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListObatKategori(ctx context.Context, page, pageSize int, filter *dto.FilterObatKategoriRequest) ([]models.ObatKategori, int64, error) {
	var items []models.ObatKategori
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ObatKategori{}).Where("deleted_at IS NULL")
	if filter.Code != "" {
		query = query.Where("code ILIKE ?", "%"+filter.Code+"%")
	}
	if filter.Label != "" {
		query = query.Where("label ILIKE ?", "%"+filter.Label+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := query.
		Scopes(ObatKategoriSort.Scope(filter.SortBy, filter.SortOrder)).
		Offset(offset).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateObatKategori(ctx context.Context, m *models.ObatKategori) error {
	return r.db.WithContext(ctx).
		Model(m).
		Where("id = ? AND deleted_at IS NULL", m.ID).
		Updates(m).Error
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteObatKategori(ctx context.Context, id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.ObatKategori{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
		}).Error
}
