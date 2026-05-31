package service

import (
	"ppdb-smk-backend/internal/repository"
)

type LaporanService struct {
	antrianRepo    *repository.AntrianRepository
	kompetensiRepo *repository.KompetensiRepository
}

func NewLaporanService(
	antrianRepo *repository.AntrianRepository,
	kompetensiRepo *repository.KompetensiRepository,
) *LaporanService {
	return &LaporanService{
		antrianRepo:    antrianRepo,
		kompetensiRepo: kompetensiRepo,
	}
}

func (s *LaporanService) GetLaporan(tanggalMulai, tanggalSelesai string, kompetensiID int64) ([]map[string]interface{}, error) {
	return s.antrianRepo.GetLaporan(tanggalMulai, tanggalSelesai, kompetensiID)
}

func (s *LaporanService) GetLaporanDetail(tanggalMulai, tanggalSelesai string, kompetensiID int64) ([]map[string]interface{}, error) {
	return s.antrianRepo.GetLaporanDetail(tanggalMulai, tanggalSelesai, kompetensiID)
}

func (s *LaporanService) GetAllKompetensi() ([]map[string]interface{}, error) {
	list, err := s.kompetensiRepo.GetAll()
	if err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	for _, k := range list {
		result = append(result, map[string]interface{}{
			"id":   k.ID,
			"nama": k.Nama,
		})
	}
	return result, nil
}
