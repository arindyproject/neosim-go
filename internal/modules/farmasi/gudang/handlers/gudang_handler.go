package handlers

import (
	"io"
	"net/http"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"
	"neosim_go/internal/shared/binding"
	he "neosim_go/internal/shared/httputil"

	"github.com/labstack/echo/v5"
)

// ─── ListGudang ─────────────────────────────────────────────────────
//
//	@Summary		Get list of FarmasiGudang
//	@Description	Get paginated list of FarmasiGudang
//	@Tags			farmasi/gudang
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.FarmasiGudangResponse}
//	@Router			/farmasi/gudang [get]
func (h *FarmasiGudangHandler) ListGudang(c *echo.Context) error {

	filter := dto.FilterFarmasiGudangRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListGudang(c.Request().Context(),page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetGudangByID ───────────────────────────────────────────────────
//
//	@Summary		Get FarmasiGudang
//	@Description	Get FarmasiGudang by :id
//	@Tags			farmasi/gudang
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"FarmasiGudang ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router			/farmasi/gudang/{id} [get]
func (h *FarmasiGudangHandler) GetGudangByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetGudangByID(c.Request().Context(),id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateGudang ────────────────────────────────────────────────────
//
//	@Summary		Create FarmasiGudang
//	@Description	Create New FarmasiGudang
//	@Tags			farmasi/gudang
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateFarmasiGudangRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router			/farmasi/gudang [post]
func (h *FarmasiGudangHandler) CreateGudang(c *echo.Context) error {
	var req dto.CreateFarmasiGudangRequest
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
	item, err := h.service.CreateGudang(c.Request().Context(),&req,  actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateGudang ────────────────────────────────────────────────────
//
//	@Summary		Update FarmasiGudang
//	@Description	Update FarmasiGudang by :id
//	@Tags			farmasi/gudang
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int						true	"FarmasiGudang ID"
//	@Param			body	body		dto.UpdateFarmasiGudangRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router			/farmasi/gudang/{id} [put]
func (h *FarmasiGudangHandler) UpdateGudang(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	var req dto.UpdateFarmasiGudangRequest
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
	item, err := h.service.UpdateGudang(c.Request().Context(),id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "FarmasiGudang tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteGudang ────────────────────────────────────────────────────
//
//	@Summary		Delete FarmasiGudang
//	@Description	Delete FarmasiGudang by :id
//	@Tags			farmasi/gudang
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"FarmasiGudang ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/{id} [delete]
func (h *FarmasiGudangHandler) DeleteGudang(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteGudang(c.Request().Context(),id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "FarmasiGudang tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
