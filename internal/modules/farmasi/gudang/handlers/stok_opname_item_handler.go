package handlers

import (
	"io"
	"net/http"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/shared/binding"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

// Method di bawah ini ditempelkan ke struct FarmasiGudangHandler yang
// sama dengan handler entitas utama (lihat handlers/handler.go). Nama method
// diberi suffix StokOpnameItem agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListStokOpnameItem ──────────────────────────────────────────────────────
//
//	@Summary		Get list of StokOpnameItem
//	@Description	Get paginated list of StokOpnameItem
//	@Tags			farmasi/gudang/stok_opname_items
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.StokOpnameItemResponse}
//	@Router			/farmasi/gudang/stok_opname_items [get]
func (h *FarmasiGudangHandler) ListStokOpnameItem(c *echo.Context) error {
	filter := dto.FilterStokOpnameItemRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListStokOpnameItem(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetStokOpnameItemByID ───────────────────────────────────────────────────
//
//	@Summary		Get StokOpnameItem
//	@Description	Get StokOpnameItem by :id
//	@Tags			farmasi/gudang/stok_opname_items
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"StokOpnameItem ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.StokOpnameItemResponse}
//	@Router			/farmasi/gudang/stok_opname_items/{id} [get]
func (h *FarmasiGudangHandler) GetStokOpnameItemByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetStokOpnameItemByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateStokOpnameItem ────────────────────────────────────────────────────
//
//	@Summary		Create StokOpnameItem
//	@Description	Create New StokOpnameItem
//	@Tags			farmasi/gudang/stok_opname_items
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateStokOpnameItemRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.StokOpnameItemResponse}
//	@Router			/farmasi/gudang/stok_opname_items [post]
func (h *FarmasiGudangHandler) CreateStokOpnameItem(c *echo.Context) error {
	var req dto.CreateStokOpnameItemRequest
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
	item, err := h.service.CreateStokOpnameItem(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateStokOpnameItem ────────────────────────────────────────────────────
//
//	@Summary		Update StokOpnameItem
//	@Description	Update StokOpnameItem by :id
//	@Tags			farmasi/gudang/stok_opname_items
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"StokOpnameItem ID"
//	@Param			body	body		dto.UpdateStokOpnameItemRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.StokOpnameItemResponse}
//	@Router			/farmasi/gudang/stok_opname_items/{id} [put]
func (h *FarmasiGudangHandler) UpdateStokOpnameItem(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateStokOpnameItemRequest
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
	item, err := h.service.UpdateStokOpnameItem(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "StokOpnameItem tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteStokOpnameItem ────────────────────────────────────────────────────
//
//	@Summary		Delete StokOpnameItem
//	@Description	Delete StokOpnameItem by :id
//	@Tags			farmasi/gudang/stok_opname_items
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"StokOpnameItem ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/stok_opname_items/{id} [delete]
func (h *FarmasiGudangHandler) DeleteStokOpnameItem(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteStokOpnameItem(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "StokOpnameItem tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
