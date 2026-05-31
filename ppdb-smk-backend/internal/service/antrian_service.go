package service

import (
	"fmt"
	"time"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/utils"
)

var (
	ErrDuplicateNISN      = fmt.Errorf("NISN sudah terdaftar")
	ErrQuotaFull          = fmt.Errorf("kuota kompetensi sudah penuh")
	ErrKompetensiNotFound = fmt.Errorf("kompetensi tidak ditemukan")
	ErrAntrianNotFound    = fmt.Errorf("antrian tidak ditemukan")
	ErrNoWaitingQueue     = fmt.Errorf("tidak ada antrian menunggu")
)

type AntrianService struct {
	antrianRepo    *repository.AntrianRepository
	kompetensiRepo *repository.KompetensiRepository
	logRepo        *repository.LogRepository
}

func NewAntrianService(
	antrianRepo *repository.AntrianRepository,
	kompetensiRepo *repository.KompetensiRepository,
	logRepo *repository.LogRepository,
) *AntrianService {
	return &AntrianService{
		antrianRepo:    antrianRepo,
		kompetensiRepo: kompetensiRepo,
		logRepo:        logRepo,
	}
}

func (s *AntrianService) AmbilAntrian(req *models.AmbilAntrianRequest) (*models.Antrian, error) {
	exists, err := s.antrianRepo.CheckNisnExists(req.Nisn)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDuplicateNISN
	}

	kompetensi, err := s.kompetensiRepo.GetByID(req.KompetensiID)
	if err != nil {
		return nil, err
	}
	if kompetensi == nil {
		return nil, ErrKompetensiNotFound
	}

	if !kompetensi.IsActive {
		return nil, fmt.Errorf("kompetensi sedang tidak aktif")
	}

	tx := s.kompetensiRepo.BeginTx()

	counter, err := s.kompetensiRepo.IncrementCounter(tx, kompetensi.ID)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	nomorAntrian := generateNomorAntrian(kompetensi.Kode, counter)

	antrian := &models.Antrian{
		KompetensiID: kompetensi.ID,
		NomorAntrian: nomorAntrian,
		NomorUrut:    counter,
		NamaLengkap:  req.NamaLengkap,
		Nisn:         req.Nisn,
		AsalSekolah:  req.AsalSekolah,
		NoWa:         req.NoWa,
		Status:       "waiting",
		WaktuAmbil:   time.Now(),
	}

	if err := s.antrianRepo.CreateWithTx(tx, antrian); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	antrian.Kompetensi = *kompetensi
	return antrian, nil
}

func generateNomorAntrian(kode string, counter int) string {
	return fmt.Sprintf("%s-%s-%04d", kode, time.Now().Format("060102"), counter)
}

func (s *AntrianService) GetStatusByNomor(nomor string) (*models.StatusAntrianResponse, error) {
	antrian, err := s.antrianRepo.GetByNomorAntrian(nomor)
	if err != nil {
		return nil, err
	}
	if antrian == nil {
		return nil, ErrAntrianNotFound
	}

	waitingBefore, _ := s.antrianRepo.CountWaitingBefore(antrian.KompetensiID, antrian.ID)
	estimasiMenit := waitingBefore * 3
	perkiraan := "Segera dipanggil"
	if estimasiMenit > 0 {
		perkiraan = fmt.Sprintf("Sekitar %d menit lagi", estimasiMenit)
	}

	statusText := map[string]string{
		"waiting":    "Menunggu dipanggil",
		"called":     "Sedang dipanggil, silakan menuju loket",
		"processing": "Sedang diproses",
		"done":       "Selesai",
		"skip":       "Dibatalkan",
	}[antrian.Status]

	return &models.StatusAntrianResponse{
		NomorAntrian:   antrian.NomorAntrian,
		Kompetensi:     antrian.Kompetensi.Nama,
		Loket:          antrian.Kompetensi.Loket,
		Status:         antrian.Status,
		StatusText:     statusText,
		AntrianSebelum: int(waitingBefore),
		PerkiraanWaktu: perkiraan,
	}, nil
}

func (s *AntrianService) GetStatusByNisn(nisn string) (*models.Antrian, error) {
	return s.antrianRepo.GetByNisn(nisn)
}

func (s *AntrianService) GetByID(id int64) (*models.Antrian, error) {
	return s.antrianRepo.GetByID(id)
}

func (s *AntrianService) PanggilBerikutnya(kompetensiID int64, petugasID int64) (*models.Antrian, error) {
	next, err := s.antrianRepo.GetNextWaiting(kompetensiID)
	if err != nil {
		return nil, err
	}
	if next == nil {
		return nil, ErrNoWaitingQueue
	}

	if err := s.antrianRepo.Panggil(next.ID, time.Now()); err != nil {
		return nil, err
	}

	s.logRepo.Log(petugasID, "PANGGIL", fmt.Sprintf("Memanggil antrian %s", next.NomorAntrian), "")

	return next, nil
}

func (s *AntrianService) Skip(id int64, petugasID int64) error {
	antrian, err := s.antrianRepo.GetByID(id)
	if err != nil {
		return err
	}
	if antrian == nil {
		return ErrAntrianNotFound
	}

	if err := s.antrianRepo.UpdateStatus(id, "skip"); err != nil {
		return err
	}

	s.logRepo.Log(petugasID, "SKIP", fmt.Sprintf("Skip antrian %s", antrian.NomorAntrian), "")
	return nil
}

func (s *AntrianService) Unskip(id int64, petugasID int64) error {
	antrian, err := s.antrianRepo.GetByID(id)
	if err != nil {
		return err
	}
	if antrian == nil {
		return ErrAntrianNotFound
	}

	if err := s.antrianRepo.UpdateStatus(id, "waiting"); err != nil {
		return err
	}

	s.logRepo.Log(petugasID, "UNSKIP", fmt.Sprintf("Kembalikan antrian %s ke waiting", antrian.NomorAntrian), "")
	return nil
}

func (s *AntrianService) Purge(petugasID int64) error {
	if err := s.antrianRepo.DeleteAll(); err != nil {
		return err
	}
	s.logRepo.Log(petugasID, "PURGE", "Menghapus semua data pendaftar", "")
	return nil
}

func (s *AntrianService) Selesaikan(antrianID int64, req *models.SelesaiRequest, petugasID int64) error {
	antrian, err := s.antrianRepo.GetByID(antrianID)
	if err != nil {
		return err
	}
	if antrian == nil {
		return ErrAntrianNotFound
	}

	tglLahir := utils.ParseDate(req.TanggalLahir)

	data := map[string]interface{}{
		"tempat_lahir":   req.TempatLahir,
		"tanggal_lahir":  tglLahir,
		"jenis_kelamin":  req.JenisKelamin,
		"alamat":         req.Alamat,
		"nama_ortu":      req.NamaOrtu,
		"pekerjaan_ortu": req.PekerjaanOrtu,
		"berkas_ijazah":  req.BerkasIjazah,
		"berkas_kk":      req.BerkasKk,
		"berkas_akta":    req.BerkasAkta,
		"berkas_kip":     req.BerkasKip,
		"berkas_foto":    req.BerkasFoto,
		"berkas_rapot":   req.BerkasRapot,
		"berkas_spjtm":   req.BerkasSpjtm,
	}

	wasDone := antrian.Status == "done"

	if err := s.antrianRepo.Selesaikan(antrianID, data, time.Now()); err != nil {
		return err
	}

	if !wasDone {
		if err := s.kompetensiRepo.IncrementTerisi(antrian.KompetensiID); err != nil {
			return err
		}
	}

	s.logRepo.Log(petugasID, "SELESAI", fmt.Sprintf("Menyelesaikan antrian %s", antrian.NomorAntrian), "")
	return nil
}

func (s *AntrianService) GetDashboardData(kompetensiID int64) (map[string]interface{}, error) {
	stats, err := s.antrianRepo.GetStats(kompetensiID)
	if err != nil {
		return nil, err
	}

	waitingList, err := s.antrianRepo.GetWaitingList(kompetensiID, 10)
	if err != nil {
		return nil, err
	}

	currentCalled, err := s.antrianRepo.GetCurrentCalled(kompetensiID)
	if err != nil {
		return nil, err
	}

	skippedList, err := s.antrianRepo.GetSkippedList(kompetensiID, 20)
	if err != nil {
		return nil, err
	}

	kompetensi, err := s.kompetensiRepo.GetByID(kompetensiID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"stats":          stats,
		"waiting_list":   waitingList,
		"current_called": currentCalled,
		"skipped_list":   skippedList,
		"kompetensi":     kompetensi,
	}, nil
}

func (s *AntrianService) GetMonitorData() ([]models.MonitorResponse, error) {
	list, err := s.kompetensiRepo.GetAll()
	if err != nil {
		return nil, err
	}

	var result []models.MonitorResponse
	for _, k := range list {
		currentCalled, _ := s.antrianRepo.GetCurrentCalled(k.ID)
		waitingList, _ := s.antrianRepo.GetWaitingList(k.ID, 3)

		resp := models.MonitorResponse{
			ID:            k.ID,
			Kode:          k.Kode,
			Nama:          k.Nama,
			Loket:         k.Loket,
			Warna:         k.Warna,
			Kuota:         k.Kuota,
			Terisi:        k.Terisi,
			Sisa:          k.Kuota - k.Terisi,
			CurrentCalled: currentCalled != nil,
			NextQueue:     []string{},
		}

		if resp.Sisa < 0 {
			resp.Sisa = 0
		}

		if currentCalled != nil {
			resp.CurrentNomor = currentCalled.NomorAntrian
		}

		for _, w := range waitingList {
			resp.NextQueue = append(resp.NextQueue, w.NomorAntrian)
		}

		result = append(result, resp)
	}

	return result, nil
}
