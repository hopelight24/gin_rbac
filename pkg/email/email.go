package email

import (
	"fmt"
	"log"
	"net/smtp"

	"deshiadvisor_backend/config"
)

// SendOTP sends OTP via SMTP or logs it in console if SMTP not configured.
func SendOTP(cfg config.Config, to, code, purpose string) error {
	if cfg.SMTPHost == "" || cfg.SMTPUser == "" || cfg.SMTPPass == "" {
		log.Printf("[DEV] OTP for %s (%s): %s", to, purpose, code)
		return nil
	}

	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%s", cfg.SMTPHost, cfg.SMTPPort)

	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: Your OTP\r\n\r\nYour OTP for %s is: %s\r\n", to, purpose, code))

	return smtp.SendMail(addr, auth, cfg.FromEmail, []string{to}, msg)
}
