package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"ppdb-smk-backend/internal/config"
	"ppdb-smk-backend/internal/database"
	"ppdb-smk-backend/internal/router"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close(db)

	// Tables already created via database/migration.sql
	// AutoMigrate skipped to avoid GORM constraint naming conflicts
	// database.AutoMigrate(db)

	if cfg.ServerMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := os.MkdirAll(cfg.UploadDir+"/ijazah", 0755); err != nil {
		log.Fatal("Failed to create upload directory:", err)
	}
	if err := os.MkdirAll(cfg.UploadDir+"/kk", 0755); err != nil {
		log.Fatal("Failed to create upload directory:", err)
	}

	r := router.SetupRouter(db, cfg)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
