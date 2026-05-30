package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type LaporanHandler struct {
	laporanService *service.LaporanService
}

func NewLaporanHandler(laporanService *service.LaporanService) *LaporanHandler {
	return &LaporanHandler{laporanService: laporanService}
}

func (h *LaporanHandler) GetLaporan(c *gin.Context) {
	tanggal := c.Query("tanggal")
	kompIDStr := c.Query("kompetensi_id")

	var kompetensiID int64
	if kompIDStr != "" {
		id, err := strconv.ParseInt(kompIDStr, 10, 64)
		if err == nil {
			kompetensiID = id
		}
	}

	data, err := h.laporanService.GetLaporan(tanggal, kompetensiID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil laporan", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}

func (h *LaporanHandler) ExportCSV(c *gin.Context) {
	tanggal := c.Query("tanggal")
	kompIDStr := c.Query("kompetensi_id")

	var kompetensiID int64
	if kompIDStr != "" {
		id, err := strconv.ParseInt(kompIDStr, 10, 64)
		if err == nil {
			kompetensiID = id
		}
	}

	data, err := h.laporanService.GetLaporanDetail(tanggal, kompetensiID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal export", err.Error())
		return
	}

	utils.ExportLaporanCSV(c, data)
}

func (h *LaporanHandler) GetLaporanDetail(c *gin.Context) {
	tanggal := c.Query("tanggal")
	kompIDStr := c.Query("kompetensi_id")

	var kompetensiID int64
	if kompIDStr != "" {
		id, err := strconv.ParseInt(kompIDStr, 10, 64)
		if err == nil {
			kompetensiID = id
		}
	}

	data, err := h.laporanService.GetLaporanDetail(tanggal, kompetensiID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil detail laporan", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}
