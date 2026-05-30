package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Username atau password salah", nil)
			return
		}
		if err == service.ErrUserInactive {
			utils.ErrorResponse(c, http.StatusForbidden, "Akun tidak aktif", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal login", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login berhasil", resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt64("user_id")

	user, err := h.authService.GetUserByID(userID)
	if err != nil || user == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User tidak ditemukan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", user.ToMinimal())
}

func (h *AuthHandler) Logout(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "Logout berhasil", nil)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	if err := h.authService.ChangePassword(userID, req.CurrentPassword, req.NewPassword); err != nil {
		if err == service.ErrInvalidCredentials {
			utils.ErrorResponse(c, http.StatusBadRequest, "Password saat ini salah", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengganti password", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password berhasil diganti", nil)
}
