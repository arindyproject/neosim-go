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
// diberi suffix ObatRak agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListObatRak ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatRak
//	@Description	Get paginated list of ObatRak
//	@Tags			farmasi/obat/rak
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatRakResponse}
//	@Router			/farmasi/obat/obat_raks [get]
func (h *FarmasiObatHandler) ListObatRak(c *echo.Context) error {
	filter := dto.FilterObatRakRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObatRak(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetObatRakByID ───────────────────────────────────────────────────
//
//	@Summary		Get ObatRak
//	@Description	Get ObatRak by :id
//	@Tags			farmasi/obat/rak
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatRak ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.ObatRakResponse}
//	@Router			/farmasi/obat/obat_raks/{id} [get]
func (h *FarmasiObatHandler) GetObatRakByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetObatRakByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateObatRak ────────────────────────────────────────────────────
//
//	@Summary		Create ObatRak
//	@Description	Create New ObatRak
//	@Tags			farmasi/obat/rak
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateObatRakRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.ObatRakResponse}
//	@Router			/farmasi/obat/obat_raks [post]
func (h *FarmasiObatHandler) CreateObatRak(c *echo.Context) error {
	var req dto.CreateObatRakRequest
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
	item, err := h.service.CreateObatRak(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateObatRak ────────────────────────────────────────────────────
//
//	@Summary		Update ObatRak
//	@Description	Update ObatRak by :id
//	@Tags			farmasi/obat/rak
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"ObatRak ID"
//	@Param			body	body		dto.UpdateObatRakRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.ObatRakResponse}
//	@Router			/farmasi/obat/obat_raks/{id} [put]
func (h *FarmasiObatHandler) UpdateObatRak(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateObatRakRequest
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
	item, err := h.service.UpdateObatRak(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "ObatRak tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteObatRak ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatRak
//	@Description	Delete ObatRak by :id
//	@Tags			farmasi/obat/rak
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatRak ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_raks/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatRak(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatRak(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatRak tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
