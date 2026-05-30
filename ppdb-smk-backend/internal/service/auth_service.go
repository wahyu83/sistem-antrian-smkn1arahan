package service

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"ppdb-smk-backend/internal/models"
	"ppdb-smk-backend/internal/repository"
	"ppdb-smk-backend/internal/utils"
)

var (
	ErrInvalidCredentials = errors.New("username atau password salah")
	ErrUserInactive       = errors.New("akun tidak aktif")
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
	jwtExpire time.Duration
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string, jwtExpire time.Duration) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

func (s *AuthService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := utils.GenerateJWT(user.ID, user.Username, user.Role, user.KompetensiID, s.jwtSecret, s.jwtExpire)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user.LastLogin = &now
	s.userRepo.Update(user.ID, map[string]interface{}{"last_login": now})

	return &models.LoginResponse{
		Token: token,
		User:  user.ToMinimal(),
	}, nil
}

func (s *AuthService) ChangePassword(userID int64, currentPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user tidak ditemukan")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(userID, string(hash))
}

func (s *AuthService) AdminChangePassword(targetUserID int64, newPassword string) error {
	user, err := s.userRepo.GetByID(targetUserID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user tidak ditemukan")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(targetUserID, string(hash))
}

func (s *AuthService) GetUserByID(id int64) (*models.User, error) {
	return s.userRepo.GetByID(id)
}
