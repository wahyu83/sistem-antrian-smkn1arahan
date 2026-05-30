package models

import "time"

type KompetensiKeahlian struct {
	ID             int64     `json:"id" gorm:"primaryKey"`
	Kode           string    `json:"kode" gorm:"uniqueIndex;size:5;not null"`
	Nama           string    `json:"nama" gorm:"size:100;not null"`
	Kuota          int       `json:"kuota" gorm:"default:36"`
	Terisi         int       `json:"terisi" gorm:"default:0"`
	Loket          string    `json:"loket" gorm:"size:10;not null"`
	Warna          string    `json:"warna" gorm:"size:7;default:#eab308"`
	CounterTerakhir int      `json:"counter_terakhir" gorm:"default:0"`
	IsActive       bool      `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (KompetensiKeahlian) TableName() string {
	return "kompetensi_keahlian"
}

type KompetensiResponse struct {
	ID     int64  `json:"id"`
	Kode   string `json:"kode"`
	Nama   string `json:"nama"`
	Kuota  int    `json:"kuota"`
	Terisi int    `json:"terisi"`
	Sisa   int    `json:"sisa"`
	Loket  string `json:"loket"`
	Warna  string `json:"warna"`
	IsFull bool   `json:"is_full"`
}

func (k *KompetensiKeahlian) ToResponse() KompetensiResponse {
	sisa := k.Kuota - k.Terisi
	if sisa < 0 {
		sisa = 0
	}
	return KompetensiResponse{
		ID:     k.ID,
		Kode:   k.Kode,
		Nama:   k.Nama,
		Kuota:  k.Kuota,
		Terisi: k.Terisi,
		Sisa:   sisa,
		Loket:  k.Loket,
		Warna:  k.Warna,
		IsFull: k.Terisi >= k.Kuota,
	}
}
