package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type AntrianHandler struct {
	antrianService *service.AntrianService
}

func NewAntrianHandler(antrianService *service.AntrianService) *AntrianHandler {
	return &AntrianHandler{antrianService: antrianService}
}

func (h *AntrianHandler) AmbilAntrian(c *gin.Context) {
	var req models.AmbilAntrianRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	antrian, err := h.antrianService.AmbilAntrian(&req)
	if err != nil {
		switch err {
		case service.ErrDuplicateNISN:
			utils.ErrorResponse(c, http.StatusConflict, "NISN sudah terdaftar", nil)
		case service.ErrQuotaFull:
			utils.ErrorResponse(c, http.StatusConflict, "Kuota kompetensi ini sudah penuh", nil)
		case service.ErrKompetensiNotFound:
			utils.ErrorResponse(c, http.StatusNotFound, "Kompetensi tidak ditemukan", nil)
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil antrian", err.Error())
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Antrian berhasil diambil", gin.H{
		"id":            antrian.ID,
		"nomor_antrian": antrian.NomorAntrian,
		"kompetensi":    antrian.Kompetensi.Nama,
		"loket":         antrian.Kompetensi.Loket,
		"antrian_ke":    antrian.NomorUrut,
	})
}

func (h *AntrianHandler) GetStatusByNomor(c *gin.Context) {
	nomor := c.Param("nomor")

	status, err := h.antrianService.GetStatusByNomor(nomor)
	if err != nil {
		if err == service.ErrAntrianNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mendapat status", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", status)
}

func (h *AntrianHandler) GetStatusByNisn(c *gin.Context) {
	nisn := c.Param("nisn")

	antrian, err := h.antrianService.GetStatusByNisn(nisn)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mendapat status", err.Error())
		return
	}
	if antrian == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Data tidak ditemukan", nil)
		return
	}

	status, _ := h.antrianService.GetStatusByNomor(antrian.NomorAntrian)
	utils.SuccessResponse(c, http.StatusOK, "Success", status)
}

func (h *AntrianHandler) GetAntrianByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	antrian, err := h.antrianService.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	if antrian == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", antrian)
}

func (h *AntrianHandler) PanggilAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")
	kompetensiID := c.GetInt64("kompetensi_id")

	antrian, err := h.antrianService.PanggilBerikutnya(kompetensiID, userID)
	if err != nil {
		if err == service.ErrNoWaitingQueue {
			utils.ErrorResponse(c, http.StatusNotFound, "Tidak ada antrian menunggu", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memanggil antrian", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Antrian dipanggil", gin.H{
		"id":            antrian.ID,
		"nomor_antrian": antrian.NomorAntrian,
		"nama_lengkap":  antrian.NamaLengkap,
	})
}

func (h *AntrianHandler) PanggilUlang(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	antrian, err := h.antrianService.GetByID(id)
	if err != nil || antrian == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
		return
	}

	_ = userID
	utils.SuccessResponse(c, http.StatusOK, "Panggil ulang", gin.H{
		"id":            antrian.ID,
		"nomor_antrian": antrian.NomorAntrian,
		"nama_lengkap":  antrian.NamaLengkap,
	})
}

func (h *AntrianHandler) SkipAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	if err := h.antrianService.Skip(id, userID); err != nil {
		if err == service.ErrAntrianNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal skip antrian", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Antrian dilewati", nil)
}

func (h *AntrianHandler) UnskipAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	if err := h.antrianService.Unskip(id, userID); err != nil {
		if err == service.ErrAntrianNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengembalikan antrian", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Antrian dikembalikan ke waiting", nil)
}

func (h *AntrianHandler) DashboardPetugas(c *gin.Context) {
	kompetensiID := c.GetInt64("kompetensi_id")

	data, err := h.antrianService.GetDashboardData(kompetensiID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil dashboard", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}

func (h *AntrianHandler) SelesaikanAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req models.SelesaiRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	if err := h.antrianService.Selesaikan(req.AntrianID, &req, userID); err != nil {
		if err == service.ErrAntrianNotFound {
			utils.ErrorResponse(c, http.StatusNotFound, "Antrian tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menyimpan data", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Data berhasil disimpan", nil)
}

func (h *AntrianHandler) GetMonitorData(c *gin.Context) {
	data, err := h.antrianService.GetMonitorData()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil monitor", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", data)
}

func (h *AntrianHandler) PurgeAntrian(c *gin.Context) {
	userID := c.GetInt64("user_id")

	if err := h.antrianService.Purge(userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus data pendaftar", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Semua data pendaftar berhasil dihapus", nil)
}
