package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type KompetensiHandler struct {
	kompetensiService *service.KompetensiService
}

func NewKompetensiHandler(kompetensiService *service.KompetensiService) *KompetensiHandler {
	return &KompetensiHandler{kompetensiService: kompetensiService}
}

func (h *KompetensiHandler) GetAll(c *gin.Context) {
	list, err := h.kompetensiService.GetAll()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Success", list)
}

func (h *KompetensiHandler) GetByKode(c *gin.Context) {
	kode := c.Param("kode")
	k, err := h.kompetensiService.GetByKode(kode)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	if k == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Kompetensi tidak ditemukan", nil)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Success", k)
}

func (h *KompetensiHandler) GetAllAdmin(c *gin.Context) {
	list, err := h.kompetensiService.GetAllAdmin()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Success", list)
}

func (h *KompetensiHandler) Create(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	k, err := h.kompetensiService.Create(data, userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat kompetensi", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Kompetensi berhasil dibuat", k)
}

func (h *KompetensiHandler) Update(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	if err := h.kompetensiService.Update(id, data, userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal update kompetensi", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Kompetensi berhasil diupdate", nil)
}

func (h *KompetensiHandler) Delete(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", nil)
		return
	}

	if err := h.kompetensiService.Delete(id, userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus kompetensi", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Kompetensi berhasil dihapus", nil)
}
