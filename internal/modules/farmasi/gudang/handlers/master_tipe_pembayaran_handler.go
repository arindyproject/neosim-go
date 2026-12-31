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
// diberi suffix MasterTipePembayaran agar tidak bentrok dengan method entitas utama
// pada struct handler yang sama.

// ─── ListMasterTipePembayaran ──────────────────────────────────────────────────────
//
//	@Summary		Get list of MasterTipePembayaran
//	@Description	Get paginated list of MasterTipePembayaran
//	@Tags			farmasi/gudang/master_tipe_pembayarans
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.MasterTipePembayaranResponse}
//	@Router			/farmasi/gudang/master_tipe_pembayarans [get]
func (h *FarmasiGudangHandler) ListMasterTipePembayaran(c *echo.Context) error {
	filter := dto.FilterMasterTipePembayaranRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListMasterTipePembayaran(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── GetMasterTipePembayaranByID ───────────────────────────────────────────────────
//
//	@Summary		Get MasterTipePembayaran
//	@Description	Get MasterTipePembayaran by :id
//	@Tags			farmasi/gudang/master_tipe_pembayarans
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterTipePembayaran ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.MasterTipePembayaranResponse}
//	@Router			/farmasi/gudang/master_tipe_pembayarans/{id} [get]
func (h *FarmasiGudangHandler) GetMasterTipePembayaranByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetMasterTipePembayaranByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateMasterTipePembayaran ────────────────────────────────────────────────────
//
//	@Summary		Create MasterTipePembayaran
//	@Description	Create New MasterTipePembayaran
//	@Tags			farmasi/gudang/master_tipe_pembayarans
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateMasterTipePembayaranRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.MasterTipePembayaranResponse}
//	@Router			/farmasi/gudang/master_tipe_pembayarans [post]
func (h *FarmasiGudangHandler) CreateMasterTipePembayaran(c *echo.Context) error {
	var req dto.CreateMasterTipePembayaranRequest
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
	item, err := h.service.CreateMasterTipePembayaran(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateMasterTipePembayaran ────────────────────────────────────────────────────
//
//	@Summary		Update MasterTipePembayaran
//	@Description	Update MasterTipePembayaran by :id
//	@Tags			farmasi/gudang/master_tipe_pembayarans
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int							true	"MasterTipePembayaran ID"
//	@Param			body	body		dto.UpdateMasterTipePembayaranRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.MasterTipePembayaranResponse}
//	@Router			/farmasi/gudang/master_tipe_pembayarans/{id} [put]
func (h *FarmasiGudangHandler) UpdateMasterTipePembayaran(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}

	var req dto.UpdateMasterTipePembayaranRequest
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
	item, err := h.service.UpdateMasterTipePembayaran(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "MasterTipePembayaran tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteMasterTipePembayaran ────────────────────────────────────────────────────
//
//	@Summary		Delete MasterTipePembayaran
//	@Description	Delete MasterTipePembayaran by :id
//	@Tags			farmasi/gudang/master_tipe_pembayarans
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"MasterTipePembayaran ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/gudang/master_tipe_pembayarans/{id} [delete]
func (h *FarmasiGudangHandler) DeleteMasterTipePembayaran(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteMasterTipePembayaran(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "MasterTipePembayaran tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
