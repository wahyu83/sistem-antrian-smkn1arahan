package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"ppdb-smk-backend/internal/config"
	"ppdb-smk-backend/internal/models"
)

var DB *gorm.DB

func ConnectPostgres(cfg *config.Config) (*gorm.DB, error) {
	var logLevel logger.LogLevel
	if cfg.ServerMode == "development" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	DB = db
	return db, nil
}

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.KompetensiKeahlian{},
		&models.Antrian{},
		&models.HistoriAntrian{},
		&models.User{},
		&models.LogAktivitas{},
	)
	if err != nil {
		log.Fatal("Auto migration failed:", err)
	}
	log.Println("Auto migration completed")
}

func Close(db *gorm.DB) {
	sqlDB, err := db.DB()
	if err != nil {
		return
	}
	sqlDB.Close()
}
