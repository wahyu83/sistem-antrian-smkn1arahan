package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ppdb-smk-backend/internal/utils"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token tidak ditemukan", nil)
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Format token salah", nil)
			c.Abort()
			return
		}

		claims, err := utils.ValidateJWT(parts[1], jwtSecret)
		if err != nil {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Token tidak valid", err.Error())
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Set("kompetensi_id", claims.KompetensiID)

		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "admin" {
			utils.ErrorResponse(c, http.StatusForbidden, "Akses ditolak. Admin only.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func PetugasOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		if role != "petugas_loket" && role != "admin" {
			utils.ErrorResponse(c, http.StatusForbidden, "Akses ditolak. Petugas only.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
