package auth

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/models"
	"deshiadvisor_backend/pkg/email"

	"gorm.io/gorm"
)

const (
	AdminOTPPurposeEmailVerify   = "email_verify"
	AdminOTPPurposeResetPassword = "reset_password"
)

type AdminService struct {
	DB  *gorm.DB
	Cfg config.Config
}

func NewAdminService(db *gorm.DB, cfg config.Config) *AdminService {
	return &AdminService{DB: db, Cfg: cfg}
}

func (s *AdminService) generateOTP(user *models.User, purpose string) (string, error) {
	code := randomOTP()
	otp := models.OTP{
		Email:     user.Email,
		UserID:    user.ID,
		Code:      code,
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
	if err := s.DB.Create(&otp).Error; err != nil {
		return "", err
	}
	if err := email.SendOTP(s.Cfg, user.Email, code, purpose); err != nil {
		return "", err
	}
	return code, nil
}

func adminrandomOTP() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func (s *AdminService) VerifyOTP(email, code, purpose string) (*models.User, error) {
	var otp models.OTP
	if err := s.DB.Where("email = ? AND code = ? AND purpose = ? AND consumed = false", email, code, purpose).
		Where("expires_at >= ?", time.Now()).Order("id DESC").First(&otp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid or expired otp")
		}
		return nil, err
	}
	var user models.User
	if err := s.DB.Preload("Company").Where("id = ?", otp.UserID).First(&user).Error; err != nil {
		return nil, err
	}
	otp.Consumed = true
	if err := s.DB.Save(&otp).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AdminService) RequestPasswordReset(email string) error {
	var user models.User
	if err := s.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	_, err := s.generateOTP(&user, OTPPurposeResetPassword)
	return err
}

func (s *AdminService) ResetPassword(email, code, password string) error {
	user, err := s.VerifyOTP(email, code, AdminOTPPurposeResetPassword)
	if err != nil {
		return err
	}
	if err := user.SetPassword(password); err != nil {
		return err
	}
	return s.DB.Save(user).Error
}
