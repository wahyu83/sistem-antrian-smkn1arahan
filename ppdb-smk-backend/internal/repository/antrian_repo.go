package repository

import (
	"time"

	"gorm.io/gorm"
	"ppdb-smk-backend/internal/models"
)

type AntrianRepository struct {
	db *gorm.DB
}

func NewAntrianRepository(db *gorm.DB) *AntrianRepository {
	return &AntrianRepository{db: db}
}

func (r *AntrianRepository) DeleteAll() error {
	tx := r.db.Begin()

	if err := tx.Exec("DELETE FROM antrian").Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Exec("UPDATE kompetensi_keahlian SET terisi = 0, counter_terakhir = 0").Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *AntrianRepository) BeginTx() *gorm.DB {
	return r.db.Begin()
}

func (r *AntrianRepository) Create(antrian *models.Antrian) error {
	return r.db.Create(antrian).Error
}

func (r *AntrianRepository) CreateWithTx(tx *gorm.DB, antrian *models.Antrian) error {
	return tx.Create(antrian).Error
}

func (r *AntrianRepository) GetByID(id int64) (*models.Antrian, error) {
	var a models.Antrian
	err := r.db.Preload("Kompetensi").First(&a, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &a, err
}

func (r *AntrianRepository) GetByNomorAntrian(nomor string) (*models.Antrian, error) {
	var a models.Antrian
	err := r.db.Preload("Kompetensi").Where("nomor_antrian = ?", nomor).First(&a).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &a, err
}

func (r *AntrianRepository) GetByNisn(nisn string) (*models.Antrian, error) {
	var a models.Antrian
	err := r.db.Preload("Kompetensi").Where("nisn = ?", nisn).First(&a).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &a, err
}

func (r *AntrianRepository) CheckNisnExists(nisn string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Antrian{}).
		Where("nisn = ? AND status != ?", nisn, "skip").
		Count(&count).Error
	return count > 0, err
}

func (r *AntrianRepository) GetWaitingList(kompetensiID int64, limit int) ([]models.Antrian, error) {
	var list []models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "waiting").
		Order("waktu_ambil ASC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *AntrianRepository) GetNextWaiting(kompetensiID int64) (*models.Antrian, error) {
	var a models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "waiting").
		Order("waktu_ambil ASC").
		First(&a).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *AntrianRepository) GetSkippedList(kompetensiID int64, limit int) ([]models.Antrian, error) {
	var list []models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "skip").
		Order("waktu_ambil ASC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *AntrianRepository) GetCurrentCalled(kompetensiID int64) (*models.Antrian, error) {
	var a models.Antrian
	err := r.db.Where("kompetensi_id = ? AND status = ?", kompetensiID, "called").
		First(&a).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *AntrianRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).
		Update("status", status).Error
}

func (r *AntrianRepository) Panggil(id int64, waktuDipanggil time.Time) error {
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":          "called",
		"waktu_dipanggil": waktuDipanggil,
	}).Error
}

func (r *AntrianRepository) Selesaikan(id int64, data map[string]interface{}, waktuSelesai time.Time) error {
	data["status"] = "done"
	data["waktu_selesai"] = waktuSelesai
	return r.db.Model(&models.Antrian{}).Where("id = ?", id).Updates(data).Error
}

func (r *AntrianRepository) GetStats(kompetensiID int64) (map[string]int, error) {
	type stats struct {
		Waiting    int64
		Called     int64
		Processing int64
		Done       int64
		Skip       int64
	}
	var s stats
	r.db.Model(&models.Antrian{}).
		Select(`
			COUNT(*) FILTER (WHERE status = 'waiting') as waiting,
			COUNT(*) FILTER (WHERE status = 'called') as called,
			COUNT(*) FILTER (WHERE status = 'processing') as processing,
			COUNT(*) FILTER (WHERE status = 'done') as done,
			COUNT(*) FILTER (WHERE status = 'skip') as skip
		`).
		Where("kompetensi_id = ?", kompetensiID).
		Scan(&s)

	return map[string]int{
		"waiting":    int(s.Waiting),
		"called":     int(s.Called),
		"processing": int(s.Processing),
		"done":       int(s.Done),
		"skip":       int(s.Skip),
	}, nil
}

func (r *AntrianRepository) CountWaitingBefore(kompetensiID int64, antrianID int64) (int64, error) {
	var count int64
	err := r.db.Model(&models.Antrian{}).
		Where("kompetensi_id = ? AND status = ? AND id < ?", kompetensiID, "waiting", antrianID).
		Count(&count).Error
	return count, err
}

func (r *AntrianRepository) GetLaporan(tanggalMulai, tanggalSelesai string, kompetensiID int64) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	query := r.db.Table("antrian a").
		Select("a.kompetensi_id, k.nama as kompetensi_nama, k.kode as kompetensi_kode, " +
			"COUNT(*) as total, " +
			"COUNT(*) FILTER (WHERE a.status = 'waiting') as waiting, " +
			"COUNT(*) FILTER (WHERE a.status = 'called') as called, " +
			"COUNT(*) FILTER (WHERE a.status = 'processing') as processing, " +
			"COUNT(*) FILTER (WHERE a.status = 'done') as done, " +
			"COUNT(*) FILTER (WHERE a.status = 'skip') as skip").
		Joins("JOIN kompetensi_keahlian k ON k.id = a.kompetensi_id").
		Group("a.kompetensi_id, k.nama, k.kode")

	if tanggalMulai != "" {
		query = query.Where("DATE(a.waktu_ambil) >= ?", tanggalMulai)
	}
	if tanggalSelesai != "" {
		query = query.Where("DATE(a.waktu_ambil) <= ?", tanggalSelesai)
	}
	if kompetensiID > 0 {
		query = query.Where("a.kompetensi_id = ?", kompetensiID)
	}

	err := query.Find(&results).Error
	return results, err
}

func (r *AntrianRepository) GetLaporanDetail(tanggalMulai, tanggalSelesai string, kompetensiID int64) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	query := r.db.Table("antrian a").
		Select("a.id, a.nomor_antrian, a.nama_lengkap, a.nisn, a.asal_sekolah, " +
			"a.status, a.waktu_ambil, a.waktu_selesai, a.kompetensi_id, " +
			"a.berkas_ijazah, a.berkas_kk, a.berkas_akta, a.berkas_kip, a.berkas_foto, a.berkas_rapot, a.berkas_spjtm, " +
			"k.nama as kompetensi_nama, k.kode as kompetensi_kode").
		Joins("JOIN kompetensi_keahlian k ON k.id = a.kompetensi_id").
		Order("COALESCE(a.waktu_selesai, a.waktu_ambil) DESC, a.id DESC")

	if tanggalMulai != "" {
		query = query.Where("DATE(a.waktu_ambil) >= ?", tanggalMulai)
	}
	if tanggalSelesai != "" {
		query = query.Where("DATE(a.waktu_ambil) <= ?", tanggalSelesai)
	}
	if kompetensiID > 0 {
		query = query.Where("a.kompetensi_id = ?", kompetensiID)
	}

	err := query.Find(&results).Error
	return results, err
}
