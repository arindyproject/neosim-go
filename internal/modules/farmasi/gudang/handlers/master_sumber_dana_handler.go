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
// diberi suffix MasterSumberDana agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListMasterSumberDana ──────────────────────────────────────────────────────
//
//	@Summary		Get list of MasterSumberDana
//	@Description	Get paginated list of MasterSumberDana
//	@Tags			farmasi/gudang/master_sumber_Dana
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.MasterSumberDanaResponse}
//	@Router			/farmasi/gudang/master_sumber_danas [get]
func (h *FarmasiGudangHandler) ListMasterSumberDana(c *echo.Context) error {
	filter := dto.FilterMasterSumberDanaRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListMasterSumberDana(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetMasterSumberDanaByID ───────────────────────────────────────────────────
//
//	@Summary		Get MasterSumberDana
//	@Description	Get MasterSumberDana by :id
//	@Tags			farmasi/gudang/master_sumber_Dana
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterSumberDana ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.MasterSumberDanaResponse}
//	@Router			/farmasi/gudang/master_sumber_danas/{id} [get]
func (h *FarmasiGudangHandler) GetMasterSumberDanaByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetMasterSumberDanaByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateMasterSumberDana ────────────────────────────────────────────────────
//
//	@Summary		Create MasterSumberDana
//	@Description	Create New MasterSumberDana
//	@Tags			farmasi/gudang/master_sumber_Dana
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateMasterSumberDanaRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.MasterSumberDanaResponse}
//	@Router			/farmasi/gudang/master_sumber_danas [post]
func (h *FarmasiGudangHandler) CreateMasterSumberDana(c *echo.Context) error {
	var req dto.CreateMasterSumberDanaRequest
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
	item, err := h.service.CreateMasterSumberDana(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateMasterSumberDana ────────────────────────────────────────────────────
//
//	@Summary		Update MasterSumberDana
//	@Description	Update MasterSumberDana by :id
//	@Tags			farmasi/gudang/master_sumber_Dana
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"MasterSumberDana ID"
//	@Param			body	body		dto.UpdateMasterSumberDanaRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.MasterSumberDanaResponse}
//	@Router			/farmasi/gudang/master_sumber_danas/{id} [put]
func (h *FarmasiGudangHandler) UpdateMasterSumberDana(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateMasterSumberDanaRequest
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
	item, err := h.service.UpdateMasterSumberDana(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "MasterSumberDana tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteMasterSumberDana ────────────────────────────────────────────────────
//
//	@Summary		Delete MasterSumberDana
//	@Description	Delete MasterSumberDana by :id
//	@Tags			farmasi/gudang/master_sumber_Dana
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterSumberDana ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/master_sumber_danas/{id} [delete]
func (h *FarmasiGudangHandler) DeleteMasterSumberDana(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteMasterSumberDana(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "MasterSumberDana tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
