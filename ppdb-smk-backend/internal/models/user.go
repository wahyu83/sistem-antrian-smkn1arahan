package models

import "time"

type User struct {
	ID            int64              `json:"id" gorm:"primaryKey"`
	Username      string             `json:"username" gorm:"uniqueIndex;size:50;not null"`
	PasswordHash  string             `json:"-" gorm:"type:text;not null"`
	NamaLengkap   string             `json:"nama_lengkap" gorm:"size:100"`
	Role          string             `json:"role" gorm:"size:20;default:petugas_loket"`
	KompetensiID  *int64             `json:"kompetensi_id"`
	LastLogin     *time.Time         `json:"last_login"`
	IsActive      bool               `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`

	Kompetensi    KompetensiKeahlian `json:"kompetensi,omitempty" gorm:"foreignKey:KompetensiID"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  UserMinimal `json:"user"`
}

type UserMinimal struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	NamaLengkap  string `json:"nama_lengkap"`
	Role         string `json:"role"`
	KompetensiID *int64 `json:"kompetensi_id"`
}

func (u *User) ToMinimal() UserMinimal {
	return UserMinimal{
		ID:           u.ID,
		Username:     u.Username,
		NamaLengkap:  u.NamaLengkap,
		Role:         u.Role,
		KompetensiID: u.KompetensiID,
	}
}

type LogAktivitas struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"index;not null"`
	Action    string    `json:"action" gorm:"size:50;not null"`
	Detail    string    `json:"detail" gorm:"type:text"`
	IPAddress string    `json:"ip_address" gorm:"size:45"`
	CreatedAt time.Time `json:"created_at"`
}

func (LogAktivitas) TableName() string {
	return "log_aktivitas"
}

type CreateUserRequest struct {
	Username     string `json:"username" binding:"required,min=3"`
	Password     string `json:"password" binding:"required,min=6"`
	NamaLengkap  string `json:"nama_lengkap" binding:"required"`
	Role         string `json:"role" binding:"required,oneof=admin petugas_loket"`
	KompetensiID *int64 `json:"kompetensi_id"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

type AdminChangePasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6"`
}
