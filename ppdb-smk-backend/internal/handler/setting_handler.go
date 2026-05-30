package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type SettingHandler struct {
	settingService *service.SettingService
}

func NewSettingHandler(settingService *service.SettingService) *SettingHandler {
	return &SettingHandler{settingService: settingService}
}

func (h *SettingHandler) GetAll(c *gin.Context) {
	settings, err := h.settingService.GetAll()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil setting", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Success", settings)
}

func (h *SettingHandler) Update(c *gin.Context) {
	key := c.Param("key")

	var req models.UpdateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	if err := h.settingService.Update(key, req.Value); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal update setting", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Setting berhasil diupdate", nil)
}
