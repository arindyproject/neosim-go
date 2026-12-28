package handlers

import (
	"io"
	"net/http"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/shared/binding"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

// Method di bawah ini ditempelkan ke struct FarmasiObatHandler yang
// sama dengan handler entitas utama (lihat handlers/handler.go). Nama method
// diberi suffix ObatJenis agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListSelectObatJenis ───────────────────────────────────────────────
//
//	@Summary		Get list of ObatJenis for select
//	@Description	Get list of ObatJenis for select with optional search
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by label or code"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.ObatJenisSimpelResponse}
//	@Router			/farmasi/obat/obat_jeniss/select [get]
func (h *FarmasiObatHandler) ListSelectObatJenis(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListSelectObatJenis(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ─── ListObatJenis ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatJenis
//	@Description	Get paginated list of ObatJenis
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			label		query		string	false	"Filter by label (partial match)"
//	@Param			code		query		string	false	"Filter by code (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (label, code, created_at, updated_at)"	Enums(label, code, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatJenisResponse}
//	@Router			/farmasi/obat/obat_jeniss [get]
func (h *FarmasiObatHandler) ListObatJenis(c *echo.Context) error {
	filter := dto.FilterObatJenisRequest{
		Label: c.QueryParam("label"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObatJenis(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatJenisByID ───────────────────────────────────────────────────
//
//	@Summary		Get ObatJenis
//	@Description	Get ObatJenis by :id
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatJenis ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.ObatJenisResponse}
//	@Router			/farmasi/obat/obat_jeniss/{id} [get]
func (h *FarmasiObatHandler) GetObatJenisByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatJenisByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObatJenis ────────────────────────────────────────────────────
//
//	@Summary		Create ObatJenis
//	@Description	Create New ObatJenis
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateObatJenisRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.ObatJenisResponse}
//	@Router			/farmasi/obat/obat_jeniss [post]
func (h *FarmasiObatHandler) CreateObatJenis(c *echo.Context) error {
	var req dto.CreateObatJenisRequest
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
	item, err := h.service.CreateObatJenis(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObatJenis ────────────────────────────────────────────────────
//
//	@Summary		Update ObatJenis
//	@Description	Update ObatJenis by :id
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ObatJenis ID"
//	@Param			body	body		dto.UpdateObatJenisRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.ObatJenisResponse}
//	@Router			/farmasi/obat/obat_jeniss/{id} [put]
func (h *FarmasiObatHandler) UpdateObatJenis(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateObatJenisRequest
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
	item, err := h.service.UpdateObatJenis(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "ObatJenis tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObatJenis ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatJenis
//	@Description	Delete ObatJenis by :id
//	@Tags			farmasi/obat/jenis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatJenis ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_jeniss/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatJenis(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatJenis(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatJenis tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
