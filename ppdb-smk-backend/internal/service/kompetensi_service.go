package service

import (
	"fmt"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/repository"
)

type KompetensiService struct {
	kompetensiRepo *repository.KompetensiRepository
	logRepo        *repository.LogRepository
}

func NewKompetensiService(
	kompetensiRepo *repository.KompetensiRepository,
	logRepo *repository.LogRepository,
) *KompetensiService {
	return &KompetensiService{
		kompetensiRepo: kompetensiRepo,
		logRepo:        logRepo,
	}
}

func (s *KompetensiService) GetAll() ([]models.KompetensiResponse, error) {
	list, err := s.kompetensiRepo.GetAll()
	if err != nil {
		return nil, err
	}
	var resp []models.KompetensiResponse
	for _, k := range list {
		resp = append(resp, k.ToResponse())
	}
	return resp, nil
}

func (s *KompetensiService) GetAllAdmin() ([]models.KompetensiKeahlian, error) {
	return s.kompetensiRepo.GetAllAdmin()
}

func (s *KompetensiService) GetByKode(kode string) (*models.KompetensiResponse, error) {
	k, err := s.kompetensiRepo.GetByKode(kode)
	if err != nil {
		return nil, err
	}
	if k == nil {
		return nil, nil
	}
	r := k.ToResponse()
	return &r, nil
}

func (s *KompetensiService) Create(data map[string]interface{}, userID int64) (*models.KompetensiKeahlian, error) {
	kode, _ := data["kode"].(string)
	nama, _ := data["nama"].(string)
	loket, _ := data["loket"].(string)
	warna, _ := data["warna"].(string)
	if warna == "" {
		warna = "#eab308"
	}

	kuota := 36
	if v, ok := data["kuota"].(float64); ok {
		kuota = int(v)
	}

	k := &models.KompetensiKeahlian{
		Kode:  kode,
		Nama:  nama,
		Kuota: kuota,
		Loket: loket,
		Warna: warna,
	}

	if err := s.kompetensiRepo.Create(k); err != nil {
		return nil, err
	}

	s.logRepo.Log(userID, "CREATE_KOMPETENSI", fmt.Sprintf("Membuat kompetensi %s", k.Kode), "")
	return k, nil
}

func (s *KompetensiService) Update(id int64, data map[string]interface{}, userID int64) error {
	k, err := s.kompetensiRepo.GetByID(id)
	if err != nil {
		return err
	}
	if k == nil {
		return fmt.Errorf("kompetensi tidak ditemukan")
	}

	if err := s.kompetensiRepo.Update(id, data); err != nil {
		return err
	}

	s.logRepo.Log(userID, "UPDATE_KOMPETENSI", fmt.Sprintf("Update kompetensi %s", k.Kode), "")
	return nil
}

func (s *KompetensiService) Delete(id int64, userID int64) error {
	k, err := s.kompetensiRepo.GetByID(id)
	if err != nil {
		return err
	}
	if k == nil {
		return fmt.Errorf("kompetensi tidak ditemukan")
	}

	if err := s.kompetensiRepo.Delete(id); err != nil {
		return err
	}

	s.logRepo.Log(userID, "DELETE_KOMPETENSI", fmt.Sprintf("Hapus kompetensi %s", k.Kode), "")
	return nil
}
