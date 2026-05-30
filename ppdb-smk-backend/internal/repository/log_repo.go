package repository

import (
	"gorm.io/gorm"
	"ppdb-smk-backend/internal/models"
)

type LogRepository struct {
	db *gorm.DB
}

func NewLogRepository(db *gorm.DB) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) Log(userID int64, action, detail, ip string) error {
	log := models.LogAktivitas{
		UserID:    userID,
		Action:    action,
		Detail:    detail,
		IPAddress: ip,
	}
	return r.db.Create(&log).Error
}
