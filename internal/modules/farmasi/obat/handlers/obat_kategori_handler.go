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
// diberi suffix ObatKategori agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListSelectObatKategori ───────────────────────────────────────────────
//
//	@Summary		Get list of ObatKategori for select
//	@Description	Get list of ObatKategori for select with optional search
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by label or code"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.ObatKategoriSimpelResponse}
//	@Router			/farmasi/obat/obat_kategoris/select [get]
func (h *FarmasiObatHandler) ListSelectObatKategori(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListSelectObatKategori(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ─── ListObatKategori ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatKategori
//	@Description	Get paginated list of ObatKategori
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			label		query		string	false	"Filter by label (partial match)"
//	@Param			code		query		string	false	"Filter by code (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (label, code, created_at, updated_at)"	Enums(label, code, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatKategoriResponse}
//	@Router			/farmasi/obat/obat_kategoris [get]
func (h *FarmasiObatHandler) ListObatKategori(c *echo.Context) error {
	filter := dto.FilterObatKategoriRequest{
		Label: c.QueryParam("label"),
		Code:  c.QueryParam("code"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObatKategori(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatKategoriByID ───────────────────────────────────────────────────
//
//	@Summary		Get ObatKategori
//	@Description	Get ObatKategori by :id
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatKategori ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.ObatKategoriResponse}
//	@Router			/farmasi/obat/obat_kategoris/{id} [get]
func (h *FarmasiObatHandler) GetObatKategoriByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatKategoriByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObatKategori ────────────────────────────────────────────────────
//
//	@Summary		Create ObatKategori
//	@Description	Create New ObatKategori
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateObatKategoriRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.ObatKategoriResponse}
//	@Router			/farmasi/obat/obat_kategoris [post]
func (h *FarmasiObatHandler) CreateObatKategori(c *echo.Context) error {
	var req dto.CreateObatKategoriRequest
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
	item, err := h.service.CreateObatKategori(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObatKategori ────────────────────────────────────────────────────
//
//	@Summary		Update ObatKategori
//	@Description	Update ObatKategori by :id
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ObatKategori ID"
//	@Param			body	body		dto.UpdateObatKategoriRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.ObatKategoriResponse}
//	@Router			/farmasi/obat/obat_kategoris/{id} [put]
func (h *FarmasiObatHandler) UpdateObatKategori(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateObatKategoriRequest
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
	item, err := h.service.UpdateObatKategori(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "ObatKategori tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObatKategori ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatKategori
//	@Description	Delete ObatKategori by :id
//	@Tags			farmasi/obat/kategori
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatKategori ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_kategoris/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatKategori(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatKategori(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatKategori tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
