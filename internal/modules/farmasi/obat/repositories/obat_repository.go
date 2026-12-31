package repositories

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	"neosim_go/internal/shared/sorting"

	helpers "neosim_go/internal/modules/farmasi/obat/helpers"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// allowedSortColumns memetakan nilai sort_by dari client ke ekspresi kolom DB.
// Hanya key di map ini yang boleh dipakai (mencegah SQL injection lewat Order()).
var ObatSort = sorting.Config{
	Allowed: map[string]string{
		"code":          "code",
		"kfa_code":      "kfa_code",
		"bpjs_code":     "bpjs_code",
		"barcode":       "barcode",
		"name":          "name",
		"margin":        "margin",
		"margin_khusus": "margin_khusus",
		"is_aktif":      "is_aktif",
		"created_at":    "created_at",
		"updated_at":    "updated_at",
	},
	DefaultColumn: "created_at",
	DefaultDesc:   true,
	TieBreaker:    "id",
}

const (
	aksiCreate = "CREATE"
	aksiUpdate = "UPDATE"
	aksiDelete = "DELETE"
)

const selectObatLimit = 60

// agar %, _ dan \ dari user dicari sebagai teks biasa
var likeEscaper = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")

// ── Create ────────────────────────────────────────────────────────────────────
func (r *repository) CreateObat(ctx context.Context, m *models.FarmasiObat) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Kategoris.*").Create(m).Error; err != nil {
			return err
		}
		after := obatSnapshot(m)
		after["kategori_ids"] = kategoriIDsOf(m.Kategoris)
		return writeObatLog(tx, m.ID, *m.CreatedBy, aksiCreate, nil, helpers.Diff(nil, after))
	})
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (r *repository) GetObatByID(ctx context.Context, id int64) (*models.FarmasiObat, error) {
	var m models.FarmasiObat
	result := r.db.WithContext(ctx).
		Preload("SatuanBesar").
		Preload("SatuanKecil").
		Preload("Jenis").
		Preload("Golongan").
		Preload("Kategoris").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&m)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &m, result.Error
}

// ── GetByBarcode ──────────────────────────────────────────────────────────────
func (r *repository) GetObatByBarcode(ctx context.Context, barcode string) (*models.FarmasiObat, error) {
	var m models.FarmasiObat
	err := r.db.WithContext(ctx).
		Preload("SatuanBesar").
		Preload("SatuanKecil").
		Preload("Jenis").
		Preload("Golongan").
		Preload("Kategoris").
		Where("lower(barcode) = lower(?) AND is_aktif = ?", barcode, true).
		Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (r *repository) ListObat(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiObatRequest) ([]models.FarmasiObat, int64, error) {
	var items []models.FarmasiObat
	var total int64

	query := r.db.WithContext(ctx).Model(&models.FarmasiObat{}).Where("deleted_at IS NULL")

	if filter != nil {
		if v := strings.TrimSpace(filter.Code); v != "" {
			query = query.Where("code ILIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filter.KFCode); v != "" {
			query = query.Where("kfa_code ILIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filter.FHIRCode); v != "" {
			query = query.Where("fhir_code ILIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filter.BPJSCode); v != "" {
			query = query.Where("bpjs_code ILIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filter.Barcode); v != "" {
			query = query.Where("barcode ILIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filter.Name); v != "" {
			query = query.Where("name ILIKE ?", "%"+v+"%")
		}

		if filter.Psikotropika != nil {
			query = query.Where("psikotropika = ?", *filter.Psikotropika)
		}
		if filter.SupportBPJS != nil {
			query = query.Where("support_bpjs = ?", *filter.SupportBPJS)
		}
		if filter.IsAktif != nil {
			query = query.Where("is_aktif = ?", *filter.IsAktif)
		}

		if filter.SatuanBesarID != nil {
			query = query.Where("satuan_besar_id = ?", *filter.SatuanBesarID)
		}
		if filter.SatuanKecilID != nil {
			query = query.Where("satuan_kecil_id = ?", *filter.SatuanKecilID)
		}
		if filter.JenisID != nil {
			query = query.Where("jenis_id = ?", *filter.JenisID)
		}
		if filter.GolonganID != nil {
			query = query.Where("golongan_id = ?", *filter.GolonganID)
		}

		if filter.HasMarginKhusus != nil {
			if *filter.HasMarginKhusus {
				query = query.Where("margin_khusus IS NOT NULL")
			} else {
				query = query.Where("margin_khusus IS NULL")
			}
		}

		if filter.KategoriID != nil {
			query = query.Where(
				"EXISTS (SELECT 1 FROM farmasi_obat_kategori_pivots pivot WHERE pivot.farmasi_obat_id = farmasi_obats.id AND pivot.obat_kategori_id = ?)",
				*filter.KategoriID,
			)
		}

		// di ketik 1,2 yang punya 1 atau 2 semua muncul
		if len(filter.KategoriIDs) > 0 {
			query = query.Where(
				"EXISTS (SELECT 1 FROM farmasi_obat_kategori_pivots pivot WHERE pivot.farmasi_obat_id = farmasi_obats.id AND pivot.obat_kategori_id IN ?)",
				filter.KategoriIDs,
			)
		}

		// di ketik 1,2 yang punya 1 dan 2 saja yang muncul
		//if len(filter.KategoriIDs) > 0 {
		//	query = query.Where(
		//		"(SELECT COUNT(DISTINCT pivot.obat_kategori_id) FROM farmasi_obat_kategori_pivots pivot WHERE pivot.farmasi_obat_id = farmasi_obats.id AND pivot.obat_kategori_id IN ?) = ?",
		//		filter.KategoriIDs, len(filter.KategoriIDs),
		//	)
		//}

		if filter.IsKronis != nil {
			query = query.Where("is_kronis = ?", *filter.IsKronis)
		}
		if filter.IsPRB != nil {
			query = query.Where("is_prb = ?", *filter.IsPRB)
		}
		if filter.IsKemo != nil {
			query = query.Where("is_kemo = ?", *filter.IsKemo)
		}
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	sortBy, sortOrder := "", ""
	if filter != nil {
		sortBy = filter.SortBy
		sortOrder = filter.SortOrder
	}

	if err := query.
		Preload("SatuanBesar").
		Preload("SatuanKecil").
		Preload("Jenis").
		Preload("Golongan").
		Preload("Kategoris").
		Scopes(ObatSort.Scope(sortBy, sortOrder)).
		Offset(offset).
		Limit(pageSize).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (r *repository) ListSelectObat(ctx context.Context, search string) ([]models.FarmasiObat, error) {
	var items []models.FarmasiObat

	query := r.db.WithContext(ctx).
		Select("id", "code", "name").
		Where("is_aktif = ?", true)

	q := strings.TrimSpace(search)

	// limit berlaku untuk search kosong sampai 3 huruf
	if utf8.RuneCountInString(q) <= 3 {
		query = query.Limit(selectObatLimit)
	}

	if q == "" {
		query = query.Order("name ASC, id ASC")
	} else {
		q = likeEscaper.Replace(q)
		contains, prefix := "%"+q+"%", q+"%"

		query = query.
			Where("(name ILIKE ? OR code ILIKE ? OR barcode ILIKE ?)", contains, contains, contains).
			// urutan: kode/barcode persis, lalu nama berawalan kata cari, lalu sisanya
			Clauses(clause.OrderBy{Expression: clause.Expr{
				SQL:                "CASE WHEN code ILIKE ? OR barcode ILIKE ? THEN 0 WHEN name ILIKE ? THEN 1 ELSE 2 END, name ASC, id ASC",
				Vars:               []any{q, q, prefix},
				WithoutParentheses: true,
			}})
	}

	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (r *repository) UpdateObat(ctx context.Context, m *models.FarmasiObat, kategoris []models.ObatKategori, ket *string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// ambil data lama dan kunci barisnya sampai transaksi selesai
		var old models.FarmasiObat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, m.ID).Error; err != nil {
			return err
		}
		before, after := obatSnapshot(&old), obatSnapshot(m)

		if kategoris != nil {
			var oldKategoris []models.ObatKategori
			if err := tx.Model(&old).Association("Kategoris").Find(&oldKategoris); err != nil {
				return err
			}
			before["kategori_ids"] = kategoriIDsOf(oldKategoris)
			after["kategori_ids"] = kategoriIDsOf(kategoris)
		}

		if err := tx.Omit(clause.Associations).Save(m).Error; err != nil {
			return err
		}
		if kategoris != nil {
			if err := tx.Model(m).Omit("Kategoris.*").Association("Kategoris").Replace(kategoris); err != nil {
				return err
			}
		}

		changes := helpers.Diff(before, after)
		if len(changes) == 0 {
			return nil // tidak ada yang berubah, tidak perlu log
		}
		return writeObatLog(tx, m.ID, *m.UpdatedBy, aksiUpdate, ket, changes)
	})
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (r *repository) DeleteObat(ctx context.Context, id int64, deletedBy int64, alasanMenghapus *string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		updates := map[string]any{
			"deleted_at": now,
			"deleted_by": deletedBy,
			"updated_at": now,
			"updated_by": deletedBy,
		}
		if alasanMenghapus != nil {
			updates["alasan_menghapus"] = *alasanMenghapus
		}

		res := tx.Model(&models.FarmasiObat{}).
			Where("id = ? AND deleted_at IS NULL", id).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil // sudah dihapus request lain
		}

		changes := helpers.Diff(
			map[string]any{"is_deleted": false},
			map[string]any{"is_deleted": true},
		)
		return writeObatLog(tx, id, deletedBy, aksiDelete, alasanMenghapus, changes)
	})
}

// FindObatDuplicates mencari obat aktif (belum dihapus) yang datanya sama.
// Query dibuat per field supaya hasil "warning" tidak menutupi hasil "blocking".
// excludeID > 0 dipakai saat update agar tidak bentrok dengan dirinya sendiri.
func (r *repository) FindObatDuplicates(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) ([]dto.DuplicateMatch, error) {
	checks := []struct {
		field, value, where string
		blocking            bool
	}{
		{"code", c.Code, "lower(code) = lower(?)", true},
		{"barcode", c.Barcode, "lower(barcode) = lower(?)", true},
		{"name", c.Name, `lower(regexp_replace(btrim(name), '\s+', ' ', 'g')) = lower(?)`, true},
		// Kode eksternal boleh dipakai beberapa item (beda merek/kemasan): hanya peringatan
		{"kfa_code", c.KFCode, "lower(kfa_code) = lower(?)", false},
		{"bpjs_code", c.BPJSCode, "lower(bpjs_code) = lower(?)", false},
		{"fhir_code", c.FHIRCode, "lower(fhir_code) = lower(?)", false},
	}

	matches := make([]dto.DuplicateMatch, 0)
	for _, chk := range checks {
		if chk.value == "" {
			continue
		}
		var rows []models.FarmasiObat
		q := r.db.WithContext(ctx).
			Select("id", "code", "name", "is_aktif").
			Where(chk.where, chk.value)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		if err := q.Order("id").Limit(5).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			matches = append(matches, dto.DuplicateMatch{
				Field: chk.field, Value: chk.value, Blocking: chk.blocking,
				ID: row.ID, Code: row.Code, Name: row.Name, IsAktif: row.IsAktif,
			})
		}
	}
	return matches, nil
}

// CountObatRef menghitung berapa ID referensi yang benar-benar ada.
// model: &models.ObatSatuan{}, &models.ObatJenis{}, dst.
func (r *repository) CountObatRef(ctx context.Context, model any, ids []int64) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(model).Where("id IN ?", ids).Count(&total).Error
	return total, err
}

// ── Diff ──────────────────────────────────────────────────────────────────────

// obatSnapshot: field yang dicatat di log. Tambahkan di sini jika ada field baru.
func obatSnapshot(m *models.FarmasiObat) map[string]any {
	return map[string]any{
		"code":            deref(m.Code),
		"kfa_code":        deref(m.KFCode),
		"fhir_code":       deref(m.FHIRCode),
		"bpjs_code":       deref(m.BPJSCode),
		"barcode":         deref(m.Barcode),
		"name":            m.Name,
		"keterangan":      deref(m.Keterangan),
		"psikotropika":    m.Psikotropika,
		"support_bpjs":    m.SupportBPJS,
		"is_kronis":       m.IsKronis,
		"is_prb":          m.IsPRB,
		"is_kemo":         m.IsKemo,
		"satuan_besar_id": m.SatuanBesarID,
		"satuan_kecil_id": m.SatuanKecilID,
		"pack":            round2(m.Pack),
		"jenis_id":        m.JenisID,
		"golongan_id":     m.GolonganID,
		"margin":          round2(m.Margin),
		"margin_khusus":   roundPtr(m.MarginKhusus),
		"is_aktif":        m.IsAktif,
	}
}

func kategoriIDsOf(items []models.ObatKategori) []int64 {
	ids := make([]int64, 0, len(items))
	for _, k := range items {
		ids = append(ids, k.ID)
	}
	slices.Sort(ids)
	return ids
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

// round2 menyamakan presisi dengan kolom numeric(x,2)
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func roundPtr(p *float64) any {
	if p == nil {
		return nil
	}
	return round2(*p)
}
