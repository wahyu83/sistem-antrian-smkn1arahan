package repository

import (
	"gorm.io/gorm"

	"ppdb-smk-backend/internal/models"
)

type SettingRepository struct {
	db *gorm.DB
}

func NewSettingRepository(db *gorm.DB) *SettingRepository {
	return &SettingRepository{db: db}
}

func (r *SettingRepository) Get(key string) (*models.Setting, error) {
	var s models.Setting
	err := r.db.Where("key = ?", key).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}

func (r *SettingRepository) GetAll() ([]models.Setting, error) {
	var settings []models.Setting
	err := r.db.Order("key ASC").Find(&settings).Error
	return settings, err
}

func (r *SettingRepository) Upsert(key, value string) error {
	return r.db.Where(models.Setting{Key: key}).
		Assign(models.Setting{Value: value}).
		FirstOrCreate(&models.Setting{Key: key, Value: value}).Error
}
