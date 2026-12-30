package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"neosim_go/internal/modules/farmasi/gudang/contracts"
	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/modules/farmasi/gudang/models"
	"neosim_go/internal/shared/sorting"
)

func NewGudangRepository(db *gorm.DB) contracts.FarmasiGudangRepository {
	return &repository{db: db}
}

var GudangSort = sorting.Config{
	Allowed: map[string]string{
		"code": "code", "name": "name", "tipe": "tipe", "is_aktif": "is_aktif",
		"terima_pembelian": "terima_pembelian", "created_at": "created_at", "updated_at": "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

var likeEscaper = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")

func like(v string) string { return "%" + likeEscaper.Replace(v) + "%" }

func (r *repository) CreateGudang(ctx context.Context, m *models.FarmasiGudang) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *repository) first(q *gorm.DB) (*models.FarmasiGudang, error) {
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
	return r.first(r.db.WithContext(ctx).Where("id = ?", id))
}

func (r *repository) GetGudangByCode(ctx context.Context, code string) (*models.FarmasiGudang, error) {
	return r.first(r.db.WithContext(ctx).Where("lower(code) = lower(?)", code))
}

func (r *repository) ListGudang(ctx context.Context, page, pageSize int, f *dto.FilterFarmasiGudangRequest) ([]models.FarmasiGudang, int64, error) {
	var items []models.FarmasiGudang
	var total int64
	q := r.db.WithContext(ctx).Model(&models.FarmasiGudang{})

	for _, x := range []struct{ col, val string }{
		{"code", f.Code}, {"name", f.Name}, {"description", f.Description},
		{"satusehat_location_id", f.SatusehatLocationID},
	} {
		if v := strings.TrimSpace(x.val); v != "" {
			q = q.Where(x.col+" ILIKE ?", like(v))
		}
	}
	if v := strings.ToUpper(strings.TrimSpace(f.Tipe)); v != "" {
		q = q.Where("tipe = ?", v)
	}
	if f.TerimaPembelian != nil {
		q = q.Where("terima_pembelian = ?", *f.TerimaPembelian)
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

func (r *repository) UpdateGudang(ctx context.Context, m *models.FarmasiGudang) error {
	res := r.db.WithContext(ctx).Model(m).Select("*").
		Omit("id", "created_at", "created_by", "deleted_at").
		Updates(m)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

func (r *repository) ToggleAktifGudang(ctx context.Context, id, updatedBy int64) error {
	res := r.db.WithContext(ctx).Model(&models.FarmasiGudang{}).Where("id = ?", id).
		Updates(map[string]any{
			"is_aktif":   gorm.Expr("NOT is_aktif"),
			"updated_by": updatedBy,
			"updated_at": time.Now(),
		})
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

func (r *repository) DeleteGudang(ctx context.Context, id, deletedBy int64) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&models.FarmasiGudang{}).Where("id = ?", id).
		Updates(map[string]any{"deleted_at": now, "updated_at": now, "updated_by": deletedBy})
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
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

func (r *repository) FindGudangDuplicates(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error) {
	checks := []struct{ field, value, where string }{
		{"code", c.Code, "lower(code) = lower(?)"},
		{"name", c.Name, "lower(name) = lower(?)"},
		{"satusehat_location_id", c.SatusehatLocationID, "satusehat_location_id = ?"},
	}
	out := make([]dto.DuplicateMatch, 0)
	for _, ck := range checks {
		if ck.value == "" {
			continue
		}
		var rows []models.FarmasiGudang
		q := r.db.WithContext(ctx).Select("id", "code", "name", "is_aktif").Where(ck.where, ck.value)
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
