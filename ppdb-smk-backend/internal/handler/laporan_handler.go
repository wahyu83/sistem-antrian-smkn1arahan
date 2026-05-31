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

func (h *LaporanHandler) getDateParams(c *gin.Context) (string, string, int64) {
	tanggalMulai := c.Query("tanggal_mulai")
	tanggalSelesai := c.Query("tanggal_selesai")
	kompIDStr := c.Query("kompetensi_id")

	var kompetensiID int64
	if kompIDStr != "" {
		id, err := strconv.ParseInt(kompIDStr, 10, 64)
		if err == nil {
			kompetensiID = id
		}
	}

	return tanggalMulai, tanggalSelesai, kompetensiID
}

func (h *LaporanHandler) GetLaporan(c *gin.Context) {
	mu, sa, kid := h.getDateParams(c)

	data, err := h.laporanService.GetLaporan(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil laporan", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}

func (h *LaporanHandler) ExportCSV(c *gin.Context) {
	mu, sa, kid := h.getDateParams(c)

	rekap, err := h.laporanService.GetLaporan(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal export", err.Error())
		return
	}

	detail, err := h.laporanService.GetLaporanDetail(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal export", err.Error())
		return
	}

	utils.ExportLaporanCSV(c, rekap, detail)
}

func (h *LaporanHandler) ExportPDF(c *gin.Context) {
	mu, sa, kid := h.getDateParams(c)

	rekap, err := h.laporanService.GetLaporan(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal export", err.Error())
		return
	}

	detail, err := h.laporanService.GetLaporanDetail(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal export", err.Error())
		return
	}

	utils.ExportLaporanPDF(c, rekap, detail, mu, sa)
}

func (h *LaporanHandler) GetLaporanDetail(c *gin.Context) {
	mu, sa, kid := h.getDateParams(c)

	data, err := h.laporanService.GetLaporanDetail(mu, sa, kid)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil detail laporan", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}
