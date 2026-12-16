package handlers

import (
	"io"
	"net/http"

	"neosim_go/internal/modules/farmasi/obat/dto"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"
	"neosim_go/internal/shared/binding"
	he "neosim_go/internal/shared/httputil"

	"github.com/labstack/echo/v5"
)

// ─── ListObat ─────────────────────────────────────────────────────
//
//	@Summary		Get list of FarmasiObat
//	@Description	Get paginated list of FarmasiObat
//	@Tags			farmasi/obat
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.FarmasiObatResponse}
//	@Router			/farmasi/obat [get]
func (h *FarmasiObatHandler) ListObat(c *echo.Context) error {

	filter := dto.FilterFarmasiObatRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListObat(c.Request().Context(),page, pageSize, &filter, actor)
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
	item, err := h.service.GetObatByID(c.Request().Context(),id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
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
	item, err := h.service.CreateObat(c.Request().Context(),&req,  actor)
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
//	@Param			id		path		int						true	"FarmasiObat ID"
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
	item, err := h.service.UpdateObat(c.Request().Context(),id, &req, actor)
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
//	@Param			id	path		int	true	"FarmasiObat ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/{id} [delete]
func (h *FarmasiObatHandler) DeleteObat(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObat(c.Request().Context(),id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "FarmasiObat tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
