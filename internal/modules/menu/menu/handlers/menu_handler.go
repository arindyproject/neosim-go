package handlers

import (
	"io"
	"net/http"
	"strconv"

	"neosim_go/internal/modules/menu/menu/dto"
	"neosim_go/internal/shared/binding"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

// ─── ListMenu ─────────────────────────────────────────────────────
//
//	@Summary		Get list of Menu
//	@Description	Get paginated list of Menu
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			name		query		string	false	"Filter by name (partial match)"
//	@Param			sort_by			query		string	false	"Sort column (name, created_at, updated_at)"	Enums(name, created_at, updated_at)
//	@Param			sort_order		query		string	false	"Sort direction"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.MenuResponse}
//	@Router			/menu [get]
func (h *MenuHandler) ListMenu(c *echo.Context) error {

	filter := dto.FilterMenuRequest{
		Name: c.QueryParam("name"),
		// Sorting ---------------------------
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	actor := he.BuildAuthContext(c)
	items, total, err := h.service.ListMenu(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ─── ListMenuSelect ────────────────────────────────────────────────
//
//	@Summary		Get list of Menu
//	@Description	Get paginated list of Menu
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query	string	false	"Search by name"
//	@Success		200		{object}	response.MyGoResponse{data=[]dto.MenuSelectResponse}
//	@Router			/menu/select [get]
func (h *MenuHandler) ListSelectMenu(c *echo.Context) error {
	search := c.QueryParam("search")

	actor := he.BuildAuthContext(c)
	items, err := h.service.ListMenuSelect(c.Request().Context(), search, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, "Gagal mengambil data : "+err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// ListMenuTree godoc
// @Summary      List menu dalam bentuk tree
// @Description	 Get paginated list of Menu
// @Tags		 menu/menu
// @Accept       json
// @Produce      json
// @Param        name       query  string  false  "Filter nama"
// @Param        is_active  query  bool    false  "Filter status aktif"
// @Success      200  {object}  response.MyGoResponse{data=[]dto.MenuTreeResponse}
// @Failure      401  {object}  response.MyGoResponse
// @Failure      403  {object}  response.MyGoResponse
// @Failure      500  {object}  response.MyGoResponse
// @Security     BearerAuth
// @Router       /menu/tree [get]
func (h *MenuHandler) ListMenuTree(c *echo.Context) error {
	actor := he.BuildAuthContext(c)

	filter := &dto.FilterMenuRequest{
		Name:      c.QueryParam("name"),
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}
	if v := c.QueryParam("is_active"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return response.Response(c, http.StatusBadRequest, false, "is_active harus boolean (true/false)", nil, nil)
		}
		filter.IsActive = &b
	}
	if v := c.QueryParam("parent_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return response.Response(c, http.StatusBadRequest, false, "parent_id harus integer", nil, nil)
		}
		filter.ParentID = &id
	}

	items, err := h.service.ListMenuTree(c.Request().Context(), filter, actor)
	if err != nil {
		return err
	}

	return response.Response(c, http.StatusOK, true, "OK", items, nil)
}

// ─── GetMenuByID ───────────────────────────────────────────────────
//
//	@Summary		Get Menu
//	@Description	Get Menu by :id
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Menu ID"
//	@Success		200	{object}	response.MyGoResponse{data=dto.MenuResponse}
//	@Router			/menu/{id} [get]
func (h *MenuHandler) GetMenuByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	item, err := h.service.GetMenuByID(c.Request().Context(), id, actor)
	if err != nil {
		return response.Response(c, http.StatusNotFound, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// ─── CreateMenu ────────────────────────────────────────────────────
//
//	@Summary		Create Menu
//	@Description	Create New Menu
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			body	body		dto.CreateMenuRequest	true	"Create Request"
//	@Success		201		{object}	response.MyGoResponse{data=dto.MenuResponse}
//	@Router			/menu [post]
func (h *MenuHandler) CreateMenu(c *echo.Context) error {
	var req dto.CreateMenuRequest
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
	item, err := h.service.CreateMenu(c.Request().Context(), &req, actor)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// ─── UpdateMenu ────────────────────────────────────────────────────
//
//	@Summary		Update Menu
//	@Description	Update Menu by :id
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int						true	"Menu ID"
//	@Param			body	body		dto.UpdateMenuRequest	true	"Update Request"
//	@Success		200		{object}	response.MyGoResponse{data=dto.MenuResponse}
//	@Router			/menu/{id} [put]
func (h *MenuHandler) UpdateMenu(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	var req dto.UpdateMenuRequest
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
	item, err := h.service.UpdateMenu(c.Request().Context(), id, &req, actor)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "Menu tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ─── DeleteMenu ────────────────────────────────────────────────────
//
//	@Summary		Delete Menu
//	@Description	Delete Menu by :id
//	@Tags			menu/menu
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Menu ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/menu/{id} [delete]
func (h *MenuHandler) DeleteMenu(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteMenu(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "Menu tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
