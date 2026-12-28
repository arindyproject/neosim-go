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
// diberi suffix ObatSatuan agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListSelectObatSatuan ───────────────────────────────────────────────
//
//	@Summary		Get list of ObatSatuan for select
//	@Description	Get list of ObatSatuan for select with optional search
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by label or code"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.ObatSatuanSimpelResponse}
//	@Router			/farmasi/obat/obat_satuans/select [get]
func (h *FarmasiObatHandler) ListSelectObatSatuan(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListSelectObatSatuan(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ─── ListObatSatuan ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatSatuan
//	@Description	Get paginated list of ObatSatuan
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			label		query		string	false	"Filter by label (partial match)"
//	@Param			code		query		string	false	"Filter by code (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (label, code, created_at, updated_at)"	Enums(label, code, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatSatuanResponse}
//	@Router			/farmasi/obat/obat_satuans [get]
func (h *FarmasiObatHandler) ListObatSatuan(c *echo.Context) error {
	filter := dto.FilterObatSatuanRequest{
		Label: c.QueryParam("label"),
		Code:  c.QueryParam("code"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObatSatuan(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatSatuanByID ───────────────────────────────────────────────────
//
//	@Summary		Get ObatSatuan
//	@Description	Get ObatSatuan by :id
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatSatuan ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.ObatSatuanResponse}
//	@Router			/farmasi/obat/obat_satuans/{id} [get]
func (h *FarmasiObatHandler) GetObatSatuanByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatSatuanByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObatSatuan ────────────────────────────────────────────────────
//
//	@Summary		Create ObatSatuan
//	@Description	Create New ObatSatuan
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateObatSatuanRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.ObatSatuanResponse}
//	@Router			/farmasi/obat/obat_satuans [post]
func (h *FarmasiObatHandler) CreateObatSatuan(c *echo.Context) error {
	var req dto.CreateObatSatuanRequest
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
	item, err := h.service.CreateObatSatuan(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObatSatuan ────────────────────────────────────────────────────
//
//	@Summary		Update ObatSatuan
//	@Description	Update ObatSatuan by :id
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ObatSatuan ID"
//	@Param			body	body		dto.UpdateObatSatuanRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.ObatSatuanResponse}
//	@Router			/farmasi/obat/obat_satuans/{id} [put]
func (h *FarmasiObatHandler) UpdateObatSatuan(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateObatSatuanRequest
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
	item, err := h.service.UpdateObatSatuan(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "ObatSatuan tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObatSatuan ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatSatuan
//	@Description	Delete ObatSatuan by :id
//	@Tags			farmasi/obat/satuan
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatSatuan ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_satuans/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatSatuan(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatSatuan(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatSatuan tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
