package auth

import (
	"net/http"

	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/middleware"
	"deshiadvisor_backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	DB  *gorm.DB
	Cfg config.Config
	Svc *AdminService
}

func NewAdminHandler(db *gorm.DB, cfg config.Config) *AdminHandler {
	return &AdminHandler{
		DB:  db,
		Cfg: cfg,
		Svc: NewAdminService(db, cfg),
	}
}

func (h *AdminHandler) Login(expectedRoleKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		var admin models.Admin
		if err := h.DB.Where("email = ?", req.Email).First(&admin).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid credentials",
				"status":  "error",
			})
			return
		}

		if !admin.CheckPassword(req.Password) {

			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid credentials",
				"status":  "error",
			})
			return
		}

		token, err := middleware.GenerateAdminToken(h.Cfg, &admin)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "login successful",
			"data": gin.H{
				"user": gin.H{
					"id":         admin.ID,
					"first_name": admin.FirstName,
					"last_name":  admin.LastName,
					"email":      admin.Email,
					"phone":      admin.Phone,
					"username":   admin.Username,
				},
				"user_roles": "Superadmin",
				"token": token,
				"status": "success",
			},
		})
	}
}

func (h *AdminHandler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.RequestPasswordReset(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send otp"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "if email exists, otp sent"})
}

func (h *AdminHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.Svc.ResetPassword(req.Email, req.OTP, req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password reset successful"})
}

func (h *AdminHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "logged out, discard token on client"})
}
