package services

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/modules/farmasi/obat/models"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/stringutil"

	"github.com/jackc/pgx/v5/pgconn"
)

// Pesan ini dibandingkan di handler untuk menentukan status 404
var errObatNotFound = errors.New("FarmasiObat tidak ditemukan")

// ── Create ────────────────────────────────────────────────────────────────────
func (s *service) CreateObat(ctx context.Context, req *dto.CreateFarmasiObatRequest, actor he.AuthContext) (*dto.FarmasiObatResponse, error) {
	can, err := s.canCreateFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk membuat FarmasiObat baru.", nil)
	}

	name := normalizeName(req.Name)
	if name == "" {
		return nil, appErrors.Wrap(http.StatusUnprocessableEntity, "Nama obat wajib diisi", nil)
	}
	kategoriIDs := uniqueIDs(req.KategoriIDs)

	if err := s.validateRefs(ctx, obatRefs{
		SatuanBesarID: &req.SatuanBesarID,
		SatuanKecilID: &req.SatuanKecilID,
		JenisID:       &req.JenisID,
		GolonganID:    &req.GolonganID,
		KategoriIDs:   kategoriIDs,
	}); err != nil {
		return nil, err
	}

	if err := s.ensureNotDuplicate(ctx, dto.DuplicateCriteria{
		Code:    strVal(req.Code),
		Barcode: strVal(req.Barcode),
		Name:    name,
	}, 0); err != nil {
		return nil, err
	}

	margin := 20.0
	if req.Margin != nil {
		margin = *req.Margin
	}

	var pack float64
	if req.Pack != nil {
		pack = *req.Pack
	}

	kategoris := make([]models.ObatKategori, 0, len(kategoriIDs))
	for _, kid := range kategoriIDs {
		kategoris = append(kategoris, models.ObatKategori{ID: kid})
	}

	m := &models.FarmasiObat{
		Code:          stringutil.TrimOrNil(req.Code),
		KFCode:        stringutil.TrimOrNil(req.KFCode),
		FHIRCode:      stringutil.TrimOrNil(req.FHIRCode),
		BPJSCode:      stringutil.TrimOrNil(req.BPJSCode),
		Barcode:       stringutil.TrimOrNil(req.Barcode),
		Name:          name,
		Keterangan:    stringutil.TrimOrNil(req.Keterangan),
		Psikotropika:  boolVal(req.Psikotropika, false),
		SupportBPJS:   boolVal(req.SupportBPJS, false),
		IsKronis:      boolVal(req.IsKronis, false),
		IsPRB:         boolVal(req.IsPRB, false),
		IsKemo:        boolVal(req.IsKemo, false),
		SatuanBesarID: req.SatuanBesarID,
		SatuanKecilID: req.SatuanKecilID,
		Pack:          pack,
		JenisID:       req.JenisID,
		GolonganID:    req.GolonganID,
		Kategoris:     kategoris,
		Margin:        margin,
		MarginKhusus:  req.MarginKhusus,
		IsAktif:       boolVal(req.IsAktif, true),
		CreatedBy:     &actor.UserID,
		UpdatedBy:     &actor.UserID,
	}

	if err := s.repo.CreateObat(ctx, m); err != nil {
		return nil, translateDBError(err)
	}

	s.cache.InvalidateList(context.Background(), cachePrefixObatSelectList)

	return s.obatResponse(ctx, m), nil
}

// ── GetByID ───────────────────────────────────────────────────────────────────
func (s *service) GetObatByID(ctx context.Context, id int64, actor he.AuthContext) (*dto.FarmasiObatResponse, error) {
	can, err := s.canReadFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk Melihat FarmasiObat.", nil)
	}

	m, err := s.repo.GetObatByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errObatNotFound
	}

	creator := s.buildCreator(ctx, m.CreatedBy)
	updater := s.buildCreator(ctx, m.UpdatedBy)

	return dto.ToFarmasiObatResponse(dto.FarmasiObatResponseParams{
		FarmasiObat: m,
		Creator:     creator,
		Updater:     updater,
	}), nil
}

// ── GetByBarcode ──────────────────────────────────────────────────────────────
func (s *service) GetObatByBarcode(ctx context.Context, barcode string, actor he.AuthContext) (*dto.FarmasiObatResponse, error) {
	can, err := s.canReadFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat FarmasiObat.", nil)
	}

	barcode = strings.TrimSpace(barcode) // scanner kadang menambah spasi/enter
	if barcode == "" {
		return nil, appErrors.Wrap(http.StatusBadRequest, "Barcode wajib diisi", nil)
	}

	m, err := s.repo.GetObatByBarcode(ctx, barcode)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errObatNotFound
	}

	return dto.ToFarmasiObatResponse(dto.FarmasiObatResponseParams{
		FarmasiObat: m,
		Creator:     s.buildCreator(ctx, m.CreatedBy),
		Updater:     s.buildCreator(ctx, m.UpdatedBy),
	}), nil
}

// ── ListSelect ────────────────────────────────────────────────────────────────
func (s *service) ListSelectObat(ctx context.Context, search string, actor he.AuthContext) ([]dto.ObatSelectResponse, error) {
	can, err := s.canReadFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses")
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar Obat.", nil)
	}

	ctxs := context.Background()
	cacheKey := cacheKeyObatSelectList(search)

	// 1. Cek Cache
	var cachedRes []dto.ObatSelectResponse
	if s.cache.Get(ctxs, cacheKey, &cachedRes) {
		return cachedRes, nil
	}

	items, err := s.repo.ListSelectObat(ctx, search)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, appErrors.Wrap(http.StatusNotFound, "data Obat tidak ditemukan", nil)
	}

	res := dto.ToObatSelectResponse(items)

	s.cache.SetDefault(ctxs, cacheKey, res)
	return res, nil
}

// ── List ──────────────────────────────────────────────────────────────────────
func (s *service) ListObat(ctx context.Context, page, pageSize int, filter *dto.FilterFarmasiObatRequest, actor he.AuthContext) ([]dto.FarmasiObatResponse, int64, error) {
	can, err := s.canReadFarmasiObat(ctx, actor)
	if err != nil {
		return nil, 0, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, 0, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat daftar FarmasiObat.", nil)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > s.cfg.DefaultPageSizeMax {
		pageSize = s.cfg.DefaultPageSizeMax
	}

	if filter == nil {
		filter = &dto.FilterFarmasiObatRequest{}
	}
	filter.SortBy = strings.ToLower(strings.TrimSpace(filter.SortBy))
	filter.SortOrder = strings.ToLower(strings.TrimSpace(filter.SortOrder))
	// Kosongkan jika tidak valid, agar default sorting (terbaru dulu) yang dipakai
	if filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		filter.SortOrder = ""
	}

	items, total, err := s.repo.ListObat(ctx, page, pageSize, filter)
	if err != nil {
		return nil, 0, err
	}

	creatorsMap, updatersMap := s.buildAuditMaps(ctx, items)
	return dto.ToFarmasiObatListResponse(items, creatorsMap, updatersMap), total, nil
}

// ── Update ────────────────────────────────────────────────────────────────────
func (s *service) UpdateObat(ctx context.Context, id int64, req *dto.UpdateFarmasiObatRequest, actor he.AuthContext) (*dto.FarmasiObatResponse, error) {
	can, err := s.canUpdateFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk mengubah FarmasiObat.", nil)
	}

	m, err := s.repo.GetObatByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errObatNotFound
	}

	// Cek duplikat hanya untuk nilai yang berubah,
	// agar data lama yang sudah kembar tetap bisa diedit.
	var dup dto.DuplicateCriteria
	if v := strVal(req.Code); !strings.EqualFold(v, strVal(m.Code)) {
		dup.Code = v
	}
	if v := strVal(req.Barcode); !strings.EqualFold(v, strVal(m.Barcode)) {
		dup.Barcode = v
	}
	var name string
	if req.Name != nil {
		name = normalizeName(*req.Name)
		if name == "" {
			return nil, appErrors.Wrap(http.StatusUnprocessableEntity, "Nama obat wajib diisi", nil)
		}
		if !strings.EqualFold(name, normalizeName(m.Name)) {
			dup.Name = name
		}
	}

	var kategoriIDs []int64
	var kategoris []models.ObatKategori // nil = kategori tidak diubah
	if req.KategoriIDs != nil {
		kategoriIDs = uniqueIDs(*req.KategoriIDs)
		kategoris = make([]models.ObatKategori, 0, len(kategoriIDs))
		for _, kid := range kategoriIDs {
			kategoris = append(kategoris, models.ObatKategori{ID: kid})
		}
	}

	if err := s.validateRefs(ctx, obatRefs{
		SatuanBesarID: req.SatuanBesarID,
		SatuanKecilID: req.SatuanKecilID,
		JenisID:       req.JenisID,
		GolonganID:    req.GolonganID,
		KategoriIDs:   kategoriIDs,
	}); err != nil {
		return nil, err
	}
	if err := s.ensureNotDuplicate(ctx, dup, id); err != nil {
		return nil, err
	}

	if req.Code != nil {
		m.Code = stringutil.TrimOrNil(req.Code)
	}
	if req.KFCode != nil {
		m.KFCode = stringutil.TrimOrNil(req.KFCode)
	}
	if req.FHIRCode != nil {
		m.FHIRCode = stringutil.TrimOrNil(req.FHIRCode)
	}
	if req.BPJSCode != nil {
		m.BPJSCode = stringutil.TrimOrNil(req.BPJSCode)
	}
	if req.Barcode != nil {
		m.Barcode = stringutil.TrimOrNil(req.Barcode)
	}
	if req.Name != nil {
		m.Name = name
	}
	if req.Keterangan != nil {
		m.Keterangan = stringutil.TrimOrNil(req.Keterangan)
	}
	if req.Psikotropika != nil {
		m.Psikotropika = *req.Psikotropika
	}
	if req.SupportBPJS != nil {
		m.SupportBPJS = *req.SupportBPJS
	}
	if req.IsKronis != nil {
		m.IsKronis = *req.IsKronis
	}
	if req.IsPRB != nil {
		m.IsPRB = *req.IsPRB
	}
	if req.IsKemo != nil {
		m.IsKemo = *req.IsKemo
	}
	if req.SatuanBesarID != nil {
		m.SatuanBesarID = *req.SatuanBesarID
		m.SatuanBesar = nil
	}
	if req.SatuanKecilID != nil {
		m.SatuanKecilID = *req.SatuanKecilID
		m.SatuanKecil = nil
	}
	if req.Pack != nil {
		m.Pack = *req.Pack
	}
	if req.JenisID != nil {
		m.JenisID = *req.JenisID
		m.Jenis = nil
	}
	if req.GolonganID != nil {
		m.GolonganID = *req.GolonganID
		m.Golongan = nil
	}
	if req.Margin != nil {
		m.Margin = *req.Margin
	}
	if req.ClearMarginKhusus {
		m.MarginKhusus = nil
	} else if req.MarginKhusus != nil {
		v := *req.MarginKhusus
		m.MarginKhusus = &v
	}
	if req.IsAktif != nil {
		m.IsAktif = *req.IsAktif
	}

	m.UpdatedBy = &actor.UserID
	m.UpdatedAt = time.Now()

	// Data obat dan kategori disimpan dalam satu transaksi
	if err := s.repo.UpdateObat(ctx, m, kategoris, stringutil.TrimOrNil(req.AlasanPerubahan)); err != nil {
		return nil, translateDBError(err)
	}

	s.cache.InvalidateList(context.Background(), cachePrefixObatSelectList)

	return s.obatResponse(ctx, m), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────
func (s *service) DeleteObat(ctx context.Context, id int64, req *dto.DeleteFarmasiObatRequest, actor he.AuthContext) error {
	can, err := s.canDeleteFarmasiObat(ctx, actor)
	if err != nil {
		return appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk menghapus FarmasiObat.", nil)
	}

	m, err := s.repo.GetObatByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return errObatNotFound
	}

	var alasan *string
	if req != nil {
		alasan = stringutil.TrimOrNil(req.AlasanMenghapus)
	}

	s.cache.InvalidateList(context.Background(), cachePrefixObatSelectList)

	return s.repo.DeleteObat(ctx, id, actor.UserID, alasan)
}

// ── Check Duplicate ───────────────────────────────────────────────────────────

// CheckObatDuplicate dipakai form frontend sebelum submit
func (s *service) CheckObatDuplicate(ctx context.Context, c dto.DuplicateCriteria, excludeID int64, actor he.AuthContext) ([]dto.DuplicateMatch, error) {
	can, err := s.canReadFarmasiObat(ctx, actor)
	if err != nil {
		return nil, appErrors.Internal("gagal cek akses: " + err.Error())
	}
	if !can {
		return nil, appErrors.Wrap(http.StatusForbidden,
			"Akses ditolak. Anda tidak memiliki hak akses untuk melihat FarmasiObat.", nil)
	}

	c.Code = strings.TrimSpace(c.Code)
	c.Barcode = strings.TrimSpace(c.Barcode)
	c.Name = normalizeName(c.Name)
	c.KFCode = strings.TrimSpace(c.KFCode)
	c.BPJSCode = strings.TrimSpace(c.BPJSCode)
	c.FHIRCode = strings.TrimSpace(c.FHIRCode)

	return s.repo.FindObatDuplicates(ctx, c, excludeID)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// obatResponse memuat ulang relasi lalu membentuk response.
// Jika muat ulang gagal, pakai data yang ada di memori.
func (s *service) obatResponse(ctx context.Context, m *models.FarmasiObat) *dto.FarmasiObatResponse {
	if loaded, err := s.repo.GetObatByID(ctx, m.ID); err == nil && loaded != nil {
		m = loaded
	}
	return dto.ToFarmasiObatResponse(dto.FarmasiObatResponseParams{
		FarmasiObat: m,
		Creator:     s.buildCreator(ctx, m.CreatedBy),
		Updater:     s.buildCreator(ctx, m.UpdatedBy),
	})
}

// ensureNotDuplicate menolak simpan hanya jika ada kecocokan yang blocking
func (s *service) ensureNotDuplicate(ctx context.Context, c dto.DuplicateCriteria, excludeID int64) error {
	matches, err := s.repo.FindObatDuplicates(ctx, c, excludeID)
	if err != nil {
		return appErrors.Internal("gagal cek duplikat: " + err.Error())
	}

	blocking := make([]dto.DuplicateMatch, 0, len(matches))
	for _, m := range matches {
		if m.Blocking {
			blocking = append(blocking, m)
		}
	}
	if len(blocking) > 0 {
		return &dto.DuplicateObatError{Matches: blocking}
	}
	return nil
}

type obatRefs struct {
	SatuanBesarID, SatuanKecilID, JenisID, GolonganID *int64
	KategoriIDs                                       []int64
}

// validateRefs memastikan semua ID referensi ada. nil/kosong = tidak dicek.
func (s *service) validateRefs(ctx context.Context, r obatRefs) error {
	check := func(label string, model any, ids []int64) error {
		if len(ids) == 0 {
			return nil
		}
		total, err := s.repo.CountObatRef(ctx, model, ids)
		if err != nil {
			return appErrors.Internal("gagal cek referensi: " + err.Error())
		}
		if total != int64(len(ids)) {
			return appErrors.Wrap(http.StatusUnprocessableEntity, label+" tidak ditemukan", nil)
		}
		return nil
	}
	one := func(p *int64) []int64 {
		if p == nil {
			return nil
		}
		return []int64{*p}
	}

	return errors.Join(
		check("Satuan besar", &models.ObatSatuan{}, one(r.SatuanBesarID)),
		check("Satuan kecil", &models.ObatSatuan{}, one(r.SatuanKecilID)),
		check("Jenis", &models.ObatJenis{}, one(r.JenisID)),
		check("Golongan", &models.ObatGolongan{}, one(r.GolonganID)),
		check("Kategori", &models.ObatKategori{}, r.KategoriIDs),
	)
}

// translateDBError menangani race condition: dua request lolos cek bersamaan,
// lalu salah satunya ditolak unique index di database.
func translateDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return &dto.DuplicateObatError{}
	}
	return err
}

// normalizeName: "Paracetamol   500 mg " -> "Paracetamol 500 mg"
func normalizeName(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func strVal(p *string) string {
	if v := stringutil.TrimOrNil(p); v != nil {
		return *v
	}
	return ""
}

func boolVal(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

// uniqueIDs membuang ID kembar (mencegah bentrok di tabel pivot)
func uniqueIDs(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
