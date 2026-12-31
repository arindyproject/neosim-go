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
// diberi suffix Mutasi agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListMutasi ──────────────────────────────────────────────────────
//
//	@Summary		Get list of Mutasi
//	@Description	Get paginated list of Mutasi
//	@Tags			farmasi/gudang/mutasis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.MutasiResponse}
//	@Router			/farmasi/gudang/mutasis [get]
func (h *FarmasiGudangHandler) ListMutasi(c *echo.Context) error {
	filter := dto.FilterMutasiRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListMutasi(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetMutasiByID ───────────────────────────────────────────────────
//
//	@Summary		Get Mutasi
//	@Description	Get Mutasi by :id
//	@Tags			farmasi/gudang/mutasis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Mutasi ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.MutasiResponse}
//	@Router			/farmasi/gudang/mutasis/{id} [get]
func (h *FarmasiGudangHandler) GetMutasiByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetMutasiByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateMutasi ────────────────────────────────────────────────────
//
//	@Summary		Create Mutasi
//	@Description	Create New Mutasi
//	@Tags			farmasi/gudang/mutasis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateMutasiRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.MutasiResponse}
//	@Router			/farmasi/gudang/mutasis [post]
func (h *FarmasiGudangHandler) CreateMutasi(c *echo.Context) error {
	var req dto.CreateMutasiRequest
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
	item, err := h.service.CreateMutasi(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateMutasi ────────────────────────────────────────────────────
//
//	@Summary		Update Mutasi
//	@Description	Update Mutasi by :id
//	@Tags			farmasi/gudang/mutasis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"Mutasi ID"
//	@Param			body	body		dto.UpdateMutasiRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.MutasiResponse}
//	@Router			/farmasi/gudang/mutasis/{id} [put]
func (h *FarmasiGudangHandler) UpdateMutasi(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateMutasiRequest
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
	item, err := h.service.UpdateMutasi(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "Mutasi tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteMutasi ────────────────────────────────────────────────────
//
//	@Summary		Delete Mutasi
//	@Description	Delete Mutasi by :id
//	@Tags			farmasi/gudang/mutasis
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Mutasi ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/mutasis/{id} [delete]
func (h *FarmasiGudangHandler) DeleteMutasi(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteMutasi(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "Mutasi tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
