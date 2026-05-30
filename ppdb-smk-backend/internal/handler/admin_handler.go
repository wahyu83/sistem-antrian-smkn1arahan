package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/service"
	"ppdb-smk-backend/internal/utils"
)

type AdminHandler struct {
	userRepo    *repository.UserRepository
	authService *service.AuthService
}

func NewAdminHandler(userRepo *repository.UserRepository, authService *service.AuthService) *AdminHandler {
	return &AdminHandler{userRepo: userRepo, authService: authService}
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.userRepo.GetAll()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}

	var result []models.UserMinimal
	for _, u := range users {
		result = append(result, u.ToMinimal())
	}

	utils.SuccessResponse(c, http.StatusOK, "Success", result)
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal hash password", err.Error())
		return
	}

	user := &models.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		NamaLengkap:  req.NamaLengkap,
		Role:         req.Role,
		KompetensiID: req.KompetensiID,
	}

	if err := h.userRepo.Create(user); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat user", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User berhasil dibuat", user.ToMinimal())
}

func (h *AdminHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", err.Error())
		return
	}

	user, err := h.userRepo.GetByID(id)
	if err != nil || user == nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User tidak ditemukan", nil)
		return
	}

	if user.ID == 1 {
		utils.ErrorResponse(c, http.StatusForbidden, "Tidak dapat mengubah admin utama", nil)
		return
	}

	var req models.AdminChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", err.Error())
		return
	}

	if err := h.authService.AdminChangePassword(id, req.NewPassword); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengganti password", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password user berhasil diganti", user.ToMinimal())
}

func (h *AdminHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "ID tidak valid", err.Error())
		return
	}

	if id == 1 {
		utils.ErrorResponse(c, http.StatusForbidden, "Tidak dapat menghapus admin utama", nil)
		return
	}

	if err := h.userRepo.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus user", err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User berhasil dihapus", nil)
}
