package models

import "time"

type Antrian struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	KompetensiID  int64      `json:"kompetensi_id" gorm:"index;not null"`
	NomorAntrian  string     `json:"nomor_antrian" gorm:"uniqueIndex;size:30;not null"`
	NomorUrut     int        `json:"nomor_urut" gorm:"not null"`

	NamaLengkap   string     `json:"nama_lengkap" gorm:"size:100;not null"`
	Nisn          string     `json:"nisn" gorm:"uniqueIndex;size:20;not null"`
	AsalSekolah   string     `json:"asal_sekolah" gorm:"size:100"`
	NoWa          string     `json:"no_wa" gorm:"size:15"`

	TempatLahir   string     `json:"tempat_lahir" gorm:"size:50"`
	TanggalLahir  *time.Time `json:"tanggal_lahir"`
	JenisKelamin  string     `json:"jenis_kelamin" gorm:"size:1"`
	Alamat        string     `json:"alamat" gorm:"type:text"`
	NamaOrtu      string     `json:"nama_ortu" gorm:"size:100"`
	PekerjaanOrtu string     `json:"pekerjaan_ortu" gorm:"size:50"`

	BerkasIjazah  bool `json:"berkas_ijazah" gorm:"default:false"`
	BerkasKk      bool `json:"berkas_kk" gorm:"default:false"`
	BerkasAkta    bool `json:"berkas_akta" gorm:"default:false"`
	BerkasKip     bool `json:"berkas_kip" gorm:"default:false"`
	BerkasFoto    bool `json:"berkas_foto" gorm:"default:false"`
	BerkasRapot   bool `json:"berkas_rapot" gorm:"default:false"`
	BerkasSpjtm   bool `json:"berkas_spjtm" gorm:"default:false"`

	FileIjazah    string     `json:"file_ijazah" gorm:"type:text"`
	FileKk        string     `json:"file_kk" gorm:"type:text"`

	Status        string     `json:"status" gorm:"size:20;default:waiting;index"`

	WaktuAmbil     time.Time  `json:"waktu_ambil" gorm:"autoCreateTime"`
	WaktuDipanggil *time.Time `json:"waktu_dipanggil"`
	WaktuSelesai   *time.Time `json:"waktu_selesai"`

	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Kompetensi     KompetensiKeahlian `json:"kompetensi,omitempty" gorm:"foreignKey:KompetensiID"`
}

type HistoriAntrian struct {
	Antrian
	TglArsip string `json:"tgl_arsip" gorm:"type:date;default:CURRENT_DATE"`
}

func (HistoriAntrian) TableName() string {
	return "histori_antrian"
}

func (Antrian) TableName() string {
	return "antrian"
}

type AmbilAntrianRequest struct {
	KompetensiID int64  `json:"kompetensi_id" binding:"required"`
	NamaLengkap  string `json:"nama_lengkap" binding:"required,min=3"`
	Nisn         string `json:"nisn" binding:"required,len=10"`
	AsalSekolah  string `json:"asal_sekolah"`
	NoWa         string `json:"no_wa"`
}

type StatusAntrianResponse struct {
	NomorAntrian   string `json:"nomor_antrian"`
	Kompetensi     string `json:"kompetensi"`
	Loket          string `json:"loket"`
	Status         string `json:"status"`
	StatusText     string `json:"status_text"`
	AntrianSebelum int    `json:"antrian_sebelum"`
	PerkiraanWaktu string `json:"perkiraan_waktu"`
}

type SelesaiRequest struct {
	AntrianID     int64  `form:"antrian_id"`
	TempatLahir   string `form:"tempat_lahir"`
	TanggalLahir  string `form:"tanggal_lahir"`
	JenisKelamin  string `form:"jenis_kelamin"`
	Alamat        string `form:"alamat"`
	NamaOrtu      string `form:"nama_ortu"`
	PekerjaanOrtu string `form:"pekerjaan_ortu"`
	BerkasIjazah  bool `form:"berkas_ijazah"`
	BerkasKk      bool `form:"berkas_kk"`
	BerkasAkta    bool `form:"berkas_akta"`
	BerkasKip     bool `form:"berkas_kip"`
	BerkasFoto    bool `form:"berkas_foto"`
	BerkasRapot   bool `form:"berkas_rapot"`
	BerkasSpjtm   bool `form:"berkas_spjtm"`
}

type MonitorResponse struct {
	ID            int64    `json:"id"`
	Kode          string   `json:"kode"`
	Nama          string   `json:"nama"`
	Loket         string   `json:"loket"`
	Warna         string   `json:"warna"`
	Kuota         int      `json:"kuota"`
	Terisi        int      `json:"terisi"`
	Sisa          int      `json:"sisa"`
	CurrentCalled bool     `json:"current_called"`
	CurrentNomor  string   `json:"current_nomor"`
	NextQueue     []string `json:"next_queue"`
}
