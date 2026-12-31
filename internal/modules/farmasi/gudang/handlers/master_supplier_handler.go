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
// diberi suffix MasterSupplier agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListMasterSupplier ──────────────────────────────────────────────────────
//
//	@Summary		Get list of MasterSupplier
//	@Description	Get paginated list of MasterSupplier
//	@Tags			farmasi/gudang/master_suppliers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.MasterSupplierResponse}
//	@Router			/farmasi/gudang/master_suppliers [get]
func (h *FarmasiGudangHandler) ListMasterSupplier(c *echo.Context) error {
	filter := dto.FilterMasterSupplierRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListMasterSupplier(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetMasterSupplierByID ───────────────────────────────────────────────────
//
//	@Summary		Get MasterSupplier
//	@Description	Get MasterSupplier by :id
//	@Tags			farmasi/gudang/master_suppliers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterSupplier ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.MasterSupplierResponse}
//	@Router			/farmasi/gudang/master_suppliers/{id} [get]
func (h *FarmasiGudangHandler) GetMasterSupplierByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetMasterSupplierByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateMasterSupplier ────────────────────────────────────────────────────
//
//	@Summary		Create MasterSupplier
//	@Description	Create New MasterSupplier
//	@Tags			farmasi/gudang/master_suppliers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateMasterSupplierRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.MasterSupplierResponse}
//	@Router			/farmasi/gudang/master_suppliers [post]
func (h *FarmasiGudangHandler) CreateMasterSupplier(c *echo.Context) error {
	var req dto.CreateMasterSupplierRequest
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
	item, err := h.service.CreateMasterSupplier(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateMasterSupplier ────────────────────────────────────────────────────
//
//	@Summary		Update MasterSupplier
//	@Description	Update MasterSupplier by :id
//	@Tags			farmasi/gudang/master_suppliers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"MasterSupplier ID"
//	@Param			body	body		dto.UpdateMasterSupplierRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.MasterSupplierResponse}
//	@Router			/farmasi/gudang/master_suppliers/{id} [put]
func (h *FarmasiGudangHandler) UpdateMasterSupplier(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateMasterSupplierRequest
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
	item, err := h.service.UpdateMasterSupplier(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "MasterSupplier tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteMasterSupplier ────────────────────────────────────────────────────
//
//	@Summary		Delete MasterSupplier
//	@Description	Delete MasterSupplier by :id
//	@Tags			farmasi/gudang/master_suppliers
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterSupplier ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/master_suppliers/{id} [delete]
func (h *FarmasiGudangHandler) DeleteMasterSupplier(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteMasterSupplier(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "MasterSupplier tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
