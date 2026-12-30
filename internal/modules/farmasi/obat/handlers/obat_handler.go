package handlers

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/shared/binding"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

func parseQueryBoolPtr(c *echo.Context, key string) *bool {
	raw := strings.TrimSpace(c.QueryParam(key))
	if raw == "" {
		return nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return nil
	}
	return &v
}

func parseQueryInt64Ptr(c *echo.Context, key string) *int64 {
	raw := strings.TrimSpace(c.QueryParam(key))
	if raw == "" {
		return nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return nil
	}
	return &v
}

// ─── ListSelectObat ───────────────────────────────────────────────
//
//	@Summary		Get list of Obat for select
//	@Description	Get list of Obat for select with optional search
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by name or code of barcode"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.ObatSelectResponse}
//	@Router			/farmasi/obat/select [get]
func (h *FarmasiObatHandler) ListSelectObat(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListSelectObat(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ─── ListObat ─────────────────────────────────────────────────────
//
//	@Summary		Get list of FarmasiObat
//	@Description	Get paginated list of FarmasiObat
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			code				query		string	false	"Filter by code (partial match)"
//	@Param			kfa_code			query		string	false	"Filter by KFA code (partial match)"
//	@Param			fhir_code			query		string	false	"Filter by FHIR code (partial match)"
//	@Param			bpjs_code			query		string	false	"Filter by BPJS code (partial match)"
//	@Param			barcode				query		string	false	"Filter by barcode (partial match)"
//	@Param			name				query		string	false	"Filter by name (partial match)"
//	@Param			psikotropika		query		bool	false	"Filter psikotropika"
//	@Param			support_bpjs		query		bool	false	"Filter support BPJS"
//	@Param			satuan_besar_id		query		int		false	"Filter satuan besar ID"
//	@Param			satuan_kecil_id		query		int		false	"Filter satuan kecil ID"
//	@Param			jenis_id			query		int		false	"Filter jenis ID"
//	@Param			golongan_id			query		int		false	"Filter golongan ID"
//	@Param			kategori_id			query		int		false	"Filter kategori ID"
//	@Param			kategori_ids		query		string	false	"Filter kategori IDs, pisahkan dengan koma (1,2)"
//	@Param			has_margin_khusus	query		bool	false	"Filter obat dengan margin khusus"
//	@Param			is_aktif			query		bool	false	"Filter status aktif"
//	@Param			is_kronis			query		bool	false	"Filter obat kronis"
//	@Param			is_prb				query		bool	false	"Filter obat PRB"
//	@Param			is_kemo				query		bool	false	"Filter obat kemoterapi"
//	@Param			sort_by				query		string	false	"Sort column"	Enums(code, kfa_code, bpjs_code, barcode, name, margin, margin_khusus, is_aktif, created_at, updated_at)
//	@Param			sort_order			query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page				query		int		false	"Page number"
//	@Param			page_size			query		int		false	"Page size"
//	@Success		200					{object}	response.MyGoResponse{data=[]dto.FarmasiObatResponse}
//	@Router			/farmasi/obat [get]
func (h *FarmasiObatHandler) ListObat(c *echo.Context) error {
	filter := dto.FilterFarmasiObatRequest{
		Code:            c.QueryParam("code"),
		KFCode:          c.QueryParam("kfa_code"),
		FHIRCode:        c.QueryParam("fhir_code"),
		BPJSCode:        c.QueryParam("bpjs_code"),
		Barcode:         c.QueryParam("barcode"),
		Name:            c.QueryParam("name"),
		Psikotropika:    parseQueryBoolPtr(c, "psikotropika"),
		SupportBPJS:     parseQueryBoolPtr(c, "support_bpjs"),
		SatuanBesarID:   parseQueryInt64Ptr(c, "satuan_besar_id"),
		SatuanKecilID:   parseQueryInt64Ptr(c, "satuan_kecil_id"),
		JenisID:         parseQueryInt64Ptr(c, "jenis_id"),
		GolonganID:      parseQueryInt64Ptr(c, "golongan_id"),
		KategoriID:      parseQueryInt64Ptr(c, "kategori_id"),
		KategoriIDs:     parseQueryInt64Slice(c, "kategori_ids"),
		HasMarginKhusus: parseQueryBoolPtr(c, "has_margin_khusus"),
		IsAktif:         parseQueryBoolPtr(c, "is_aktif"),
		IsKronis:        parseQueryBoolPtr(c, "is_kronis"),
		IsPRB:           parseQueryBoolPtr(c, "is_prb"),
		IsKemo:          parseQueryBoolPtr(c, "is_kemo"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObat(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatByID ───────────────────────────────────────────────────
//
//	@Summary		Get FarmasiObat
//	@Description	Get FarmasiObat by :id
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"FarmasiObat ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.FarmasiObatResponse}
//	@Router			/farmasi/obat/{id} [get]
func (h *FarmasiObatHandler) GetObatByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// GetObatByBarcode
//
//	@Summary	Cari obat dari barcode
//	@Tags		farmasi/obat
//	@Produce	json
//	@Security	BearerAuth
//	@Param		barcode	path		string	true	"Barcode"
//	@Success	200		{object}	response.MyGoResponse{data=dto.FarmasiObatResponse}
//	@Router		/farmasi/obat/{barcode}/barcode [get]
func (h *FarmasiObatHandler) GetObatByBarcode(c *echo.Context) error {
	item, err := h.service.GetObatByBarcode(c.Request().Context(), c.Param("barcode"), he.BuildAuthContext(c))
	if err != nil {
		status := http.StatusInternalServerError
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			status = appErr.Code
		} else if err.Error() == "FarmasiObat tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObat ────────────────────────────────────────────────────
//
//	@Summary		Create FarmasiObat
//	@Description	Create New FarmasiObat
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateFarmasiObatRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.FarmasiObatResponse}
//	@Router			/farmasi/obat [post]
func (h *FarmasiObatHandler) CreateObat(c *echo.Context) error {
	var req dto.CreateFarmasiObatRequest
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "Gagal membaca request body", nil, err.Error())
	}

	if errs := binding.BindErrors(body, &req); len(errs) > 0 {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (binding)", nil, errs)
	}
	if errs := validator.Validate(req); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.CreateObat(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObat ────────────────────────────────────────────────────
//
//	@Summary		Update FarmasiObat
//	@Description	Update FarmasiObat by :id
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"FarmasiObat ID"
//	@Param			body	body		dto.UpdateFarmasiObatRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.FarmasiObatResponse}
//	@Router			/farmasi/obat/{id} [put]
func (h *FarmasiObatHandler) UpdateObat(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	var req dto.UpdateFarmasiObatRequest
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "Gagal membaca request body", nil, err.Error())
	}

	if errs := binding.BindErrors(body, &req); len(errs) > 0 {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (binding)", nil, errs)
	}
	if errs := validator.Validate(req); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.UpdateObat(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "FarmasiObat tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObat ────────────────────────────────────────────────────
//
//	@Summary		Delete FarmasiObat
//	@Description	Delete FarmasiObat by :id
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int								true	"FarmasiObat ID"
//	@Param			body	body		dto.DeleteFarmasiObatRequest	false	"Delete Request"
//	@Success		200		{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/{id} [delete]
func (h *FarmasiObatHandler) DeleteObat(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req *dto.DeleteFarmasiObatRequest
	if c.Request().Body != nil {
		body, readErr := io.ReadAll(c.Request().Body)
		if readErr != nil {
			return response.Response(c, http.StatusBadRequest, false, "Gagal membaca request body", nil, readErr.Error())
		}
		if len(strings.TrimSpace(string(body))) > 0 {
			var parsed dto.DeleteFarmasiObatRequest
			if errs := binding.BindErrors(body, &parsed); len(errs) > 0 {
				return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (binding)", nil, errs)
			}
			if errs := validator.Validate(parsed); errs != nil {
				return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
			}
			req = &parsed
		}
	}

	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObat(c.Request().Context(), id, req, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "FarmasiObat tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}

// menerima ?key=1,2 maupun ?key=1&key=2
func parseQueryInt64Slice(c *echo.Context, key string) []int64 {
	var ids []int64
	for _, raw := range c.Request().URL.Query()[key] {
		for _, part := range strings.Split(raw, ",") {
			v, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err == nil && v > 0 {
				ids = append(ids, v)
			}
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids) // buang ID kembar
}
