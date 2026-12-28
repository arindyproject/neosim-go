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
// diberi suffix ObatGolongan agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListSelectObatGolongan ───────────────────────────────────────────────
//
//	@Summary		Get list of ObatGolongan for select
//	@Description	Get list of ObatGolongan for select with optional search
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by label or code"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.ObatGolonganSimpelResponse}
//	@Router			/farmasi/obat/obat_golongans/select [get]
func (h *FarmasiObatHandler) ListSelectObatGolongan(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListSelectObatGolongan(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ─── ListObatGolongan ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatGolongan
//	@Description	Get paginated list of ObatGolongan
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			label		query		string	false	"Filter by label (partial match)"
//	@Param			code		query		string	false	"Filter by code (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (label, code, created_at, updated_at)"	Enums(label, code, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatGolonganResponse}
//	@Router			/farmasi/obat/obat_golongans [get]
func (h *FarmasiObatHandler) ListObatGolongan(c *echo.Context) error {
	filter := dto.FilterObatGolonganRequest{
		Label: c.QueryParam("label"),
		Code:  c.QueryParam("code"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObatGolongan(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatGolonganByID ───────────────────────────────────────────────────
//
//	@Summary		Get ObatGolongan
//	@Description	Get ObatGolongan by :id
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatGolongan ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.ObatGolonganResponse}
//	@Router			/farmasi/obat/obat_golongans/{id} [get]
func (h *FarmasiObatHandler) GetObatGolonganByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatGolonganByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObatGolongan ────────────────────────────────────────────────────
//
//	@Summary		Create ObatGolongan
//	@Description	Create New ObatGolongan
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateObatGolonganRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.ObatGolonganResponse}
//	@Router			/farmasi/obat/obat_golongans [post]
func (h *FarmasiObatHandler) CreateObatGolongan(c *echo.Context) error {
	var req dto.CreateObatGolonganRequest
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
	item, err := h.service.CreateObatGolongan(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObatGolongan ────────────────────────────────────────────────────
//
//	@Summary		Update ObatGolongan
//	@Description	Update ObatGolongan by :id
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ObatGolongan ID"
//	@Param			body	body		dto.UpdateObatGolonganRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.ObatGolonganResponse}
//	@Router			/farmasi/obat/obat_golongans/{id} [put]
func (h *FarmasiObatHandler) UpdateObatGolongan(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateObatGolonganRequest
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
	item, err := h.service.UpdateObatGolongan(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "ObatGolongan tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObatGolongan ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatGolongan
//	@Description	Delete ObatGolongan by :id
//	@Tags			farmasi/obat/golongan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatGolongan ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_golongans/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatGolongan(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatGolongan(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatGolongan tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
