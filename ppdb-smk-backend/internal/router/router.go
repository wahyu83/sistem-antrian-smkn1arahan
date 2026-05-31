package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ppdb-smk-backend/internal/config"
	"ppdb-smk-backend/internal/handler"
	"ppdb-smk-backend/internal/middleware"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/service"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	r.Static("/uploads", cfg.UploadDir)

	kompetensiRepo := repository.NewKompetensiRepository(db)
	antrianRepo := repository.NewAntrianRepository(db)
	userRepo := repository.NewUserRepository(db)
	logRepo := repository.NewLogRepository(db)
	settingRepo := repository.NewSettingRepository(db)

	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpire)
	antrianService := service.NewAntrianService(antrianRepo, kompetensiRepo, logRepo)
	kompetensiService := service.NewKompetensiService(kompetensiRepo, logRepo)
	laporanService := service.NewLaporanService(antrianRepo, kompetensiRepo)
	settingService := service.NewSettingService(settingRepo)

	authHandler := handler.NewAuthHandler(authService)
	antrianHandler := handler.NewAntrianHandler(antrianService)
	kompetensiHandler := handler.NewKompetensiHandler(kompetensiService)
	laporanHandler := handler.NewLaporanHandler(laporanService)
	adminHandler := handler.NewAdminHandler(userRepo, authService)
	settingHandler := handler.NewSettingHandler(settingService)

	public := r.Group("/api")
	{
		public.GET("/kompetensi", kompetensiHandler.GetAll)
		public.GET("/kompetensi/:kode", kompetensiHandler.GetByKode)

		public.POST("/antrian/ambil", antrianHandler.AmbilAntrian)
		public.GET("/antrian/status/nomor/:nomor", antrianHandler.GetStatusByNomor)
		public.GET("/antrian/status/nisn/:nisn", antrianHandler.GetStatusByNisn)

		public.GET("/monitor", antrianHandler.GetMonitorData)
		public.GET("/settings", settingHandler.GetAll)

		public.POST("/auth/login", authHandler.Login)
	}

	petugas := r.Group("/api")
	petugas.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	petugas.Use(middleware.PetugasOnly())
	{
		petugas.GET("/petugas/dashboard", antrianHandler.DashboardPetugas)
		petugas.POST("/antrian/panggil", antrianHandler.PanggilAntrian)
		petugas.POST("/antrian/panggil-ulang/:id", antrianHandler.PanggilUlang)
		petugas.GET("/antrian/:id", antrianHandler.GetAntrianByID)
		petugas.POST("/antrian/selesai", antrianHandler.SelesaikanAntrian)
		petugas.POST("/antrian/skip/:id", antrianHandler.SkipAntrian)
		petugas.POST("/antrian/unskip/:id", antrianHandler.UnskipAntrian)
		petugas.POST("/auth/logout", authHandler.Logout)
		petugas.GET("/auth/me", authHandler.Me)
		petugas.PUT("/auth/change-password", authHandler.ChangePassword)
	}

	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	admin.Use(middleware.AdminOnly())
	{
		admin.GET("/kompetensi", kompetensiHandler.GetAllAdmin)
		admin.POST("/kompetensi", kompetensiHandler.Create)
		admin.PUT("/kompetensi/:id", kompetensiHandler.Update)
		admin.DELETE("/kompetensi/:id", kompetensiHandler.Delete)

		admin.GET("/laporan", laporanHandler.GetLaporan)
		admin.GET("/laporan/export", laporanHandler.ExportCSV)
		admin.GET("/laporan/export/pdf", laporanHandler.ExportPDF)
		admin.GET("/laporan/detail", laporanHandler.GetLaporanDetail)
		admin.DELETE("/antrian/purge", antrianHandler.PurgeAntrian)

		admin.GET("/users", adminHandler.ListUsers)
		admin.POST("/users", adminHandler.CreateUser)
		admin.PUT("/users/:id/password", adminHandler.UpdateUser)
		admin.DELETE("/users/:id", adminHandler.DeleteUser)

		admin.PUT("/settings/:key", settingHandler.Update)
	}

	return r
}
