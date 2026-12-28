package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"neosim_go/internal/modules/farmasi/obat/dto"
	he "neosim_go/internal/shared/httputil"
	"neosim_go/internal/shared/response"
	"neosim_go/internal/shared/validator"

	"github.com/labstack/echo/v5"
)

// ObatLog bersifat read-only, jadi hanya ada endpoint list dan detail.

// ─── ListObatLog ──────────────────────────────────────────────────────
//
//	@Summary		Get list of ObatLog
//	@Description	Get paginated list of ObatLog
//	@Tags			farmasi/obat/logs
//	@Produce		json
//	@Security		BearerAuth
//	@Param			obat_id		query		int		false	"Filter by Obat ID"
//	@Param			aksi		query		string	false	"Filter by aksi"	Enums(CREATE, UPDATE, DELETE)
//	@Param			field		query		string	false	"Filter by field yang berubah"	Enums(name, description)
//	@Param			start_date	query		string	false	"Tanggal awal (YYYY-MM-DD)"
//	@Param			end_date	query		string	false	"Tanggal akhir (YYYY-MM-DD)"
//	@Param			sort_order	query		string	false	"Urutan waktu"	Enums(asc, desc)
//	@Param			page		query		int		false	"Page number"
//	@Param			page_size	query		int		false	"Page size"
//	@Success		200			{object}	response.MyGoResponse{data=[]dto.ObatLogResponse}
//	@Router			/farmasi/obat/obat_logs [get]
func (h *FarmasiObatHandler) ListObatLog(c *echo.Context) error {
	filter := dto.FilterObatLogRequest{
		Aksi:      strings.ToUpper(strings.TrimSpace(c.QueryParam("aksi"))),
		Field:     strings.ToLower(strings.TrimSpace(c.QueryParam("field"))),
		StartDate: strings.TrimSpace(c.QueryParam("start_date")),
		EndDate:   strings.TrimSpace(c.QueryParam("end_date")),
		SortOrder: strings.ToLower(strings.TrimSpace(c.QueryParam("sort_order"))),
	}

	if raw := c.QueryParam("obat_id"); raw != "" {
		obatID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || obatID < 1 {
			return response.Response(c, http.StatusBadRequest, false, "obat_id tidak valid", nil, nil)
		}
		filter.ObatID = obatID
	}

	if errs := validator.Validate(filter); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}

	page, pageSize := he.ParsePagination(c, h.cfg)
	actor := he.BuildAuthContext(c)

	items, total, err := h.service.ListObatLog(c.Request().Context(), page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

// ListObatLogByObatID godoc
//
//	@Summary	Riwayat perubahan satu obat
//	@Tags		farmasi/obat/logs
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id			path		int		true	"Obat ID"
//	@Param		aksi		query		string	false	"Aksi"	Enums(CREATE, UPDATE, DELETE)
//	@Param		field		query		string	false	"Field"	Enums(name, description)
//	@Param		start_date	query		string	false	"YYYY-MM-DD"
//	@Param		end_date	query		string	false	"YYYY-MM-DD"
//	@Param		sort_order	query		string	false	"Urutan waktu"	Enums(asc, desc)
//	@Param		page		query		int		false	"Page number"
//	@Param		page_size	query		int		false	"Page size"
//	@Success	200			{object}	response.MyGoResponse{data=[]dto.ObatLogResponse}
//	@Router		/farmasi/obat/obat_logs/{id} [get]
func (h *FarmasiObatHandler) GetObatLogByID(c *echo.Context) error {
	obatID, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid!!", nil, nil)
	}

	filter := dto.FilterObatLogRequest{
		Aksi:      strings.ToUpper(strings.TrimSpace(c.QueryParam("aksi"))),
		Field:     strings.ToLower(strings.TrimSpace(c.QueryParam("field"))),
		StartDate: strings.TrimSpace(c.QueryParam("start_date")),
		EndDate:   strings.TrimSpace(c.QueryParam("end_date")),
		SortOrder: strings.ToLower(strings.TrimSpace(c.QueryParam("sort_order"))),
	}
	if errs := validator.Validate(filter); errs != nil {
		return response.Response(c, http.StatusUnprocessableEntity, false, "Validasi gagal (validator)", nil, errs)
	}

	page, pageSize := he.ParsePagination(c, h.cfg)
	actor := he.BuildAuthContext(c)

	items, total, err := h.service.GetObatLogByID(c.Request().Context(), obatID, page, pageSize, &filter, actor)
	if err != nil {
		return response.Response(c, http.StatusInternalServerError, false, err.Error(), nil, nil)
	}
	return response.Paginated(c, http.StatusOK, true, "Berhasil mengambil data", items, total, page, pageSize)
}

func parseObatLogFilter(c *echo.Context) dto.FilterObatLogRequest {
	query := func(key string) string { return strings.TrimSpace(c.QueryParam(key)) }

	return dto.FilterObatLogRequest{
		Aksi:      strings.ToUpper(query("aksi")),
		Field:     strings.ToLower(query("field")),
		StartDate: query("start_date"),
		EndDate:   query("end_date"),
		SortOrder: strings.ToLower(query("sort_order")),
	}
}

// ─── DeleteObatLog ────────────────────────────────────────────────────
//
//	@Summary		Delete ObatLog
//	@Description	Delete ObatLog by :id
//	@Tags			farmasi/obat/logs
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"ObatLog ID"
//	@Success		200	{object}	response.MyGoResponse{}
//	@Router			/farmasi/obat/obat_logs/{id} [delete]
func (h *FarmasiObatHandler) DeleteObatLog(c *echo.Context) error {
	id, err := he.ParseID(c)
	if err != nil {
		return response.Response(c, http.StatusBadRequest, false, "ID tidak valid", nil, nil)
	}
	actor := he.BuildAuthContext(c)
	if err := h.service.DeleteObatLog(c.Request().Context(), id, actor); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "ObatLog tidak ditemukan" {
			status = http.StatusNotFound
		}
		return response.Response(c, status, false, err.Error(), nil, nil)
	}
	return response.Response(c, http.StatusOK, true, "Data berhasil dihapus", nil, nil)
}
