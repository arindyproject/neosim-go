package handlers

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"neosim_go/internal/modules/farmasi/gudang/dto"
	"neosim_go/internal/shared/binding"
	appErrors "neosim_go/internal/shared/errors"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

func gudangError(c *echo.Context, err error) error {
	var app *appErrors.AppError
	if errors.As(err, &app) && app.Code < http.StatusInternalServerError {
		return response.Response(c, app.Code, false, err.Error(), nil, nil)
	}
	c.Logger().Error("gudang handler", "error", err)
	return response.Response(c, http.StatusInternalServerError, false, "Terjadi kesalahan pada server", nil, nil)
}

func invalidGudangID(c *echo.Context) error {
	return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
}

// ListGudang
//
//	@Summary	Daftar gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		code					query	string	false	"Kode"
//	@Param		name					query	string	false	"Nama"
//	@Param		description				query	string	false	"Deskripsi"
//	@Param		satusehat_location_id	query	string	false	"SATUSEHAT Location ID"
//	@Param		is_aktif				query	bool	false	"Status aktif"
//	@Param		sort_by					query	string	false	"Kolom"	Enums(name, created_at, updated_at)
//	@Param		sort_order				query	string	false	"Arah"	Enums(asc, desc)
//	@Param		page					query	int		false	"Halaman"
//	@Param		page_size				query	int		false	"Jumlah per halaman"
//	@Success	200	{object}	response.MyGoResponse{data=[]dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang [get]
func (h *FarmasiGudangHandler) ListGudang(c *echo.Context) error {
	filter := dto.FilterFarmasiGudangRequest{
		Code:                c.QueryParam("code"),
		Name:                c.QueryParam("name"),
		Description:         c.QueryParam("description"),
		SatusehatLocationID: c.QueryParam("satusehat_location_id"),
		SortBy:              c.QueryParam("sort_by"),
		SortOrder:           c.QueryParam("sort_order"),
	}
	if raw := c.QueryParam("is_aktif"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return response.Response(c, http.StatusBadRequest, false, "is_aktif harus true atau false", nil, nil)
		}
		filter.IsAktif = &v
	}
	page, pageSize := he.ParsePagination(c, h.cfg)

	items, total, err := h.service.ListGudang(c.Request().Context(), page, pageSize, &filter, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// SelectGudang
//
//	@Summary	Pilihan gudang aktif
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		search	query	string	false	"Cari kode atau nama"
//	@Success	200	{object}	response.MyGoResponse{data=[]dto.GudangSelectResponse}
//	@Router		/farmasi/gudang/select [get]
func (h *FarmasiGudangHandler) SelectGudang(c *echo.Context) error {
	items, err := h.service.ListSelectGudang(c.Request().Context(), c.QueryParam("search"), he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", items, nil)
}

// CheckDuplicateGudang
//
//	@Summary	Cek duplikat gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		code					query	string	false	"Kode"
//	@Param		name					query	string	false	"Nama"
//	@Param		satusehat_location_id	query	string	false	"SATUSEHAT Location ID"
//	@Param		exclude_id				query	int		false	"ID yang diabaikan"
//	@Success	200	{object}	response.MyGoResponse{data=[]dto.DuplicateMatch}
//	@Router		/farmasi/gudang/duplicate [get]
func (h *FarmasiGudangHandler) CheckDuplicateGudang(c *echo.Context) error {
	var excludeID int64
	if raw := c.QueryParam("exclude_id"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return invalidGudangID(c)
		}
		excludeID = v
	}
	criteria := dto.DuplicateCriteria{
		Code:                c.QueryParam("code"),
		Name:                c.QueryParam("name"),
		SatusehatLocationID: c.QueryParam("satusehat_location_id"),
	}
	items, err := h.service.CheckDuplicateGudang(c.Request().Context(), criteria, excludeID, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengecek data", items, nil)
}

// GetGudangByCode
//
//	@Summary	Gudang berdasarkan kode
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		code	path	string	true	"Kode"
//	@Success	200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang/code/{code} [get]
func (h *FarmasiGudangHandler) GetGudangByCode(c *echo.Context) error {
	item, err := h.service.GetGudangByCode(c.Request().Context(), c.Param("code"), he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// GetGudangByID
//
//	@Summary	Detail gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang/{id} [get]
func (h *FarmasiGudangHandler) GetGudangByID(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return invalidGudangID(c)
	}
	item, err := h.service.GetGudangByID(c.Request().Context(), id, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Berhasil mengambil data", item, nil)
}

// CreateGudang
//
//	@Summary	Buat gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		body	body	dto.CreateFarmasiGudangRequest	true	"Data"
//	@Success	201	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang [post]
func (h *FarmasiGudangHandler) CreateGudang(c *echo.Context) error {
	var req dto.CreateFarmasiGudangRequest
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "Gagal membaca request body", nil, nil)
	}
	if errs := binding.BindErrors(body, &req); len(errs) > 0 {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (binding)", nil, errs)
	}
	if errs := validator.Validate(req); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}
	item, err := h.service.CreateGudang(c.Request().Context(), &req, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusCreated, true, "Data berhasil dibuat", item, nil)
}

// UpdateGudang
//
//	@Summary	Ubah gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		id		path	int								true	"ID"
//	@Param		body	body	dto.UpdateFarmasiGudangRequest	true	"Data"
//	@Success	200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang/{id} [put]
func (h *FarmasiGudangHandler) UpdateGudang(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return invalidGudangID(c)
	}
	var req dto.UpdateFarmasiGudangRequest
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "Gagal membaca request body", nil, nil)
	}
	if errs := binding.BindErrors(body, &req); len(errs) > 0 {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (binding)", nil, errs)
	}
	if errs := validator.Validate(req); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}
	item, err := h.service.UpdateGudang(c.Request().Context(), id, &req, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil diupdate", item, nil)
}

// ToggleGudangAktif
//
//	@Summary	Aktif/nonaktifkan gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang/{id}/toggle [patch]
func (h *FarmasiGudangHandler) ToggleGudangAktif(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return invalidGudangID(c)
	}
	item, err := h.service.ToggleGudangAktif(c.Request().Context(), id, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Status berhasil diubah", item, nil)
}

// RestoreGudang
//
//	@Summary	Pulihkan gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object}	response.MyGoResponse{data=dto.FarmasiGudangResponse}
//	@Router		/farmasi/gudang/{id}/restore [patch]
func (h *FarmasiGudangHandler) RestoreGudang(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return invalidGudangID(c)
	}
	item, err := h.service.RestoreGudang(c.Request().Context(), id, he.BuildAuthContext(c))
	if err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dipulihkan", item, nil)
}

// DeleteGudang
//
//	@Summary	Hapus gudang
//	@Tags		farmasi/gudang
//	@Security	BearerAuth
//	@Param		id	path	int	true	"ID"
//	@Success	200	{object}	response.MyGoResponse{}
//	@Router		/farmasi/gudang/{id} [delete]
func (h *FarmasiGudangHandler) DeleteGudang(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return invalidGudangID(c)
	}
	if err := h.service.DeleteGudang(c.Request().Context(), id, he.BuildAuthContext(c)); err != nil {
		return gudangError(c, err)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
