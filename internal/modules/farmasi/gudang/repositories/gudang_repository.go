package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"

	"gorm.io/gorm"

	"neosim_go/internal/shared/sorting"
)

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var GudangSort = sorting.Config{
	Allowed: map[string]string{
		"name":       "name",
		"created_at": "created_at",
		"updated_at": "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

var likeEscaper = strings.NewReplacer("\\", `\\`, `%`, `\%`, `_`, `\_`)

func like(v string) string { return "%" + likeEscaper.Replace(v) + "%" }

func (r *repository) CreateGudang(ctx context.Context, m *models.FarmasiGudang) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func first(q *gorm.DB) (*models.FarmasiGudang, error) {
	var m models.FarmasiGudang
	err := q.First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *repository) GetGudangByID(ctx context.Context, id int64) (*models.FarmasiGudang, error) {
	return first(r.db.WithContext(ctx).Where("id = ?", id))
}

func (r *repository) GetGudangByCode(ctx context.Context, code string) (*models.FarmasiGudang, error) {
	return first(r.db.WithContext(ctx).Where("lower(code) = lower(?)", code))
}

func (r *repository) GetDeletedGudangByID(ctx context.Context, id int64) (*models.FarmasiGudang, error) {
	return first(r.db.WithContext(ctx).Unscoped().Where("id = ? AND deleted_at IS NOT NULL", id))
}

func (r *repository) ListGudang(ctx context.Context, page, pageSize int, f *dto.FilterFarmasiGudangRequest) ([]models.FarmasiGudang, int64, error) {
	var items []models.FarmasiGudang
	var total int64
	q := r.db.WithContext(ctx).Model(&models.FarmasiGudang{})

	for column, value := range map[string]string{
		"code":                  f.Code,
		"name":                  f.Name,
		"description":           f.Description,
		"satusehat_location_id": f.SatusehatLocationID,
	} {
		if v := strings.TrimSpace(value); v != "" {
			q = q.Where(column+" ILIKE ?", like(v))
		}
	}
	if f.IsAktif != nil {
		q = q.Where("is_aktif = ?", *f.IsAktif)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Scopes(GudangSort.Scope(f.SortBy, f.SortOrder)).
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&items).Error
	return items, total, err
}

func (r *repository) ListSelectGudang(ctx context.Context, search string) ([]models.FarmasiGudang, error) {
	var items []models.FarmasiGudang
	q := r.db.WithContext(ctx).Select("id", "code", "name").Where("is_aktif = ?", true).Limit(60)
	if s := strings.TrimSpace(search); s != "" {
		q = q.Where("(name ILIKE ? OR code ILIKE ?)", like(s), like(s))
	}
	err := q.Order("name ASC, id ASC").Find(&items).Error
	return items, err
}

func (r *repository) UpdateGudang(ctx context.Context, m *models.FarmasiGudang) error {
	return r.db.WithContext(ctx).Model(m).
		Select("code", "name", "description", "is_aktif", "satusehat_location_id", "updated_by", "updated_at").
		Updates(m).Error
}

func (r *repository) ToggleGudangAktif(ctx context.Context, id, updatedBy int64) error {
	return r.db.WithContext(ctx).Model(&models.FarmasiGudang{}).Where("id = ?", id).
		Updates(map[string]any{"is_aktif": gorm.Expr("NOT is_aktif"), "updated_by": updatedBy, "updated_at": time.Now()}).Error
}

func (r *repository) DeleteGudang(ctx context.Context, id, deletedBy int64) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.FarmasiGudang{}).Where("id = ?", id).
		Updates(map[string]any{"deleted_at": now, "updated_by": deletedBy, "updated_at": now}).Error
}

func (r *repository) RestoreGudang(ctx context.Context, id, restoredBy int64) error {
	return r.db.WithContext(ctx).Unscoped().Model(&models.FarmasiGudang{}).
		Where("id = ? AND deleted_at IS NOT NULL", id).
		Updates(map[string]any{"deleted_at": nil, "updated_by": restoredBy, "updated_at": time.Now()}).Error
}

func (r *repository) FindGudangDuplicates(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error) {
	checks := []struct{ field, value string }{
		{"code", c.Code},
		{"name", c.Name},
		{"satusehat_location_id", c.SatusehatLocationID},
	}
	out := make([]dto.DuplicateMatch, 0)
	for _, ck := range checks {
		if ck.value == "" {
			continue
		}
		var rows []models.FarmasiGudang
		// ck.field berasal dari daftar tetap di atas, bukan input pengguna.
		q := r.db.WithContext(ctx).Select("id", "code", "name", "is_aktif").
			Where("lower("+ck.field+") = lower(?)", ck.value)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		if err := q.Order("id").Limit(5).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			out = append(out, dto.DuplicateMatch{
				Field: ck.field, Value: ck.value, Blocking: true,
				ID: row.ID, Code: row.Code, Name: row.Name,
				IsAktif: row.IsAktif != nil && *row.IsAktif,
			})
		}
	}
	return out, nil
}
