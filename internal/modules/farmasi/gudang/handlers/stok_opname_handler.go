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
// diberi suffix StokOpname agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListStokOpname ──────────────────────────────────────────────────────
//
//	@Summary		Get list of StokOpname
//	@Description	Get paginated list of StokOpname
//	@Tags			farmasi/gudang/stok_opnames
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.StokOpnameResponse}
//	@Router			/farmasi/gudang/stok_opnames [get]
func (h *FarmasiGudangHandler) ListStokOpname(c *echo.Context) error {
	filter := dto.FilterStokOpnameRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListStokOpname(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetStokOpnameByID ───────────────────────────────────────────────────
//
//	@Summary		Get StokOpname
//	@Description	Get StokOpname by :id
//	@Tags			farmasi/gudang/stok_opnames
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"StokOpname ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.StokOpnameResponse}
//	@Router			/farmasi/gudang/stok_opnames/{id} [get]
func (h *FarmasiGudangHandler) GetStokOpnameByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetStokOpnameByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateStokOpname ────────────────────────────────────────────────────
//
//	@Summary		Create StokOpname
//	@Description	Create New StokOpname
//	@Tags			farmasi/gudang/stok_opnames
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateStokOpnameRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.StokOpnameResponse}
//	@Router			/farmasi/gudang/stok_opnames [post]
func (h *FarmasiGudangHandler) CreateStokOpname(c *echo.Context) error {
	var req dto.CreateStokOpnameRequest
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
	item, err := h.service.CreateStokOpname(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateStokOpname ────────────────────────────────────────────────────
//
//	@Summary		Update StokOpname
//	@Description	Update StokOpname by :id
//	@Tags			farmasi/gudang/stok_opnames
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"StokOpname ID"
//	@Param			body	body		dto.UpdateStokOpnameRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.StokOpnameResponse}
//	@Router			/farmasi/gudang/stok_opnames/{id} [put]
func (h *FarmasiGudangHandler) UpdateStokOpname(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateStokOpnameRequest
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
	item, err := h.service.UpdateStokOpname(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "StokOpname tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteStokOpname ────────────────────────────────────────────────────
//
//	@Summary		Delete StokOpname
//	@Description	Delete StokOpname by :id
//	@Tags			farmasi/gudang/stok_opnames
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"StokOpname ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/stok_opnames/{id} [delete]
func (h *FarmasiGudangHandler) DeleteStokOpname(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteStokOpname(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "StokOpname tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
