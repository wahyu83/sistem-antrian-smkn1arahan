package repository

import (
	"gorm.io/gorm"
	"ppdb-smk-backend/internal/models"
)

type KompetensiRepository struct {
	db *gorm.DB
}

func NewKompetensiRepository(db *gorm.DB) *KompetensiRepository {
	return &KompetensiRepository{db: db}
}

func (r *KompetensiRepository) GetAll() ([]models.KompetensiKeahlian, error) {
	var list []models.KompetensiKeahlian
	err := r.db.Where("is_active = ?", true).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *KompetensiRepository) GetAllAdmin() ([]models.KompetensiKeahlian, error) {
	var list []models.KompetensiKeahlian
	err := r.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (r *KompetensiRepository) GetByID(id int64) (*models.KompetensiKeahlian, error) {
	var k models.KompetensiKeahlian
	err := r.db.First(&k, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &k, err
}

func (r *KompetensiRepository) GetByKode(kode string) (*models.KompetensiKeahlian, error) {
	var k models.KompetensiKeahlian
	err := r.db.Where("kode = ?", kode).First(&k).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &k, err
}

func (r *KompetensiRepository) Create(k *models.KompetensiKeahlian) error {
	return r.db.Create(k).Error
}

func (r *KompetensiRepository) Update(id int64, updates map[string]interface{}) error {
	return r.db.Model(&models.KompetensiKeahlian{}).Where("id = ?", id).Updates(updates).Error
}

func (r *KompetensiRepository) Delete(id int64) error {
	return r.db.Delete(&models.KompetensiKeahlian{}, id).Error
}

func (r *KompetensiRepository) BeginTx() *gorm.DB {
	return r.db.Begin()
}

func (r *KompetensiRepository) IncrementCounter(tx *gorm.DB, id int64) (int, error) {
	err := tx.Model(&models.KompetensiKeahlian{}).
		Where("id = ?", id).
		UpdateColumn("counter_terakhir", gorm.Expr("counter_terakhir + 1")).Error
	if err != nil {
		return 0, err
	}

	var k models.KompetensiKeahlian
	err = tx.First(&k, id).Error
	return k.CounterTerakhir, err
}

func (r *KompetensiRepository) IncrementTerisi(id int64) error {
	return r.db.Model(&models.KompetensiKeahlian{}).
		Where("id = ?", id).
		UpdateColumn("terisi", gorm.Expr("terisi + 1")).Error
}
