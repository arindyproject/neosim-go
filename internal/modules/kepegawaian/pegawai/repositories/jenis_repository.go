package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"neosim_go/internal/modules/kepegawaian/pegawai/contracts"
	"neosim_go/internal/modules/kepegawaian/pegawai/dto"
	"neosim_go/internal/modules/kepegawaian/pegawai/models"
	"neosim_go/internal/shared/sorting"

	"gorm.io/gorm"
)

// NewJenisRepository mengembalikan struct repository yang SAMA
// dengan repository entitas utama, dilihat sebagai contracts.JenisRepository.
// Berguna untuk test Jenis yang berdiri sendiri; di production cukup
// pakai repo yang sudah dibuat lewat NewKepegawaianPegawaiRepository(db).
func NewJenisRepository(db *gorm.DB) contracts.JenisRepository {
	return &repository{db: db}
}

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var JenisSort = sorting.Config{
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
func (r *repository) CreateJenis(ctx context.Context, m *models.Jenis) error {
	return r.db.WithContext(ctx).Create(m).Error
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetJenisByID(ctx context.Context, id int64) (*models.Jenis, error) {
	var m models.Jenis
	result := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── GetByCode ─────────────────────────────────────────────────────────────────
func (r *repository) GetJenisByCode(ctx context.Context, code string) (*models.Jenis, error) {
	var m models.Jenis
	result := r.db.WithContext(ctx).Where("code = ? AND deleted_at IS NULL", code).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── GetByLabel ────────────────────────────────────────────────────────────────
func (r *repository) GetJenisByLabel(ctx context.Context, label string) (*models.Jenis, error) {
	var m models.Jenis
	result := r.db.WithContext(ctx).Where("label = ? AND deleted_at IS NULL", label).First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (r *repository) ListSelectJenis(ctx context.Context, search string) ([]models.Jenis, error) {
	var items []models.Jenis

	query := r.db.WithContext(ctx).Model(&models.Jenis{}).
		Select("id, code, label").
		Where("kepegawaian_pegawai_Jeniss.deleted_at IS NULL")

	q := strings.TrimSpace(search)
	if q != "" {
		query = query.Where("label ILIKE ? OR code ILIKE ?", "%"+q+"%", "%"+q+"%")
	} else {
		query = query.Limit(20)
	}

	if err := query.Order("label ASC").Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListJenis(ctx context.Context, page, pageSize int, filter *dto.FilterJenisRequest) ([]models.Jenis, int64, error) {
	var items []models.Jenis
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Jenis{}).Where("deleted_at IS NULL")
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
		Offset(offset).
		Limit(pageSize).
		Scopes(JenisSort.Scope(filter.SortBy, filter.SortOrder)).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateJenis(ctx context.Context, m *models.Jenis) error {
	return r.db.WithContext(ctx).Save(m).Error
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteJenis(ctx context.Context, id int64, deletedBy int64) error {
	return r.db.WithContext(ctx).
		Model(&models.Jenis{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"deleted_at": time.Now(),
			"updated_by": deletedBy,
		}).Error
}
