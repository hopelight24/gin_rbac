package auth

import (
	"errors"
	"net/http"
	"strings"

	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/middleware"
	"deshiadvisor_backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	DB  *gorm.DB
	Cfg config.Config
	Svc *Service
}

func NewHandler(db *gorm.DB, cfg config.Config) *Handler {
	return &Handler{
		DB:  db,
		Cfg: cfg,
		Svc: NewService(db, cfg),
	}
}

func (h *Handler) RegisterCompany(c *gin.Context) {
	var req RegisterCompanyRequest

	// Validate input
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check unique phone/email/username
	if err := h.checkUnique(req.Phone, req.Email, req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start Transaction
	tx := h.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start transaction"})
		return
	}

	// ----------------------------
	// 1) Create Company
	// ----------------------------
	company := models.Company{
		Name:  req.CompanyName,
		Phone: req.Phone,
		Email: req.Email,
	}

	if err := tx.Create(&company).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create company"})
		return
	}

	// ----------------------------
	// 2) Create Company Admin User
	// ----------------------------
	user := models.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Username:  req.Username,
		// CompanyID: &company.ID  (optional: depends on your design)
	}

	if err := user.SetPassword(req.Password); err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set password"})
		return
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	// ----------------------------
	// 3) Find Company Admin Role
	// ----------------------------
	var role models.Role
	if err := tx.Where("key = ?", models.RoleKeyCompanyAdmin).First(&role).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "company admin role not found"})
		return
	}

	// ----------------------------
	// 4) Create UserRole mapping
	// ----------------------------
	userRole := models.UserRole{
		UserID: user.ID,
		RoleID: role.ID,
	}

	if err := tx.Create(&userRole).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign role to user"})
		return
	}

	// ----------------------------
	// 5) Generate OTP
	// ----------------------------
	_, _ = h.Svc.generateOTP(&user, OTPPurposeEmailVerify)

	// Commit Transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "transaction commit failed"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "company registered successfully, check email for OTP verification",
	})
}

func (h *Handler) RegisterCustomer(c *gin.Context) {
	var req RegisterCustomerRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// if strings.TrimSpace(req.CompanyName) != "" {
	// 	// ignored for customers
	// }

	if err := h.checkUnique(req.Phone, req.Email, req.Username); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := models.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Username:  req.Username,
		// PrimaryRoleKey: models.RoleKeyCustomer,
	}
	if err := user.SetPassword(req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to set password"})
		return
	}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	var role models.Role
	if err := h.DB.Where("key = ?", models.RoleKeyCustomer).First(&role).Error; err == nil {
		ur := models.UserRole{UserID: user.ID, RoleID: role.ID}
		_ = h.DB.Create(&ur).Error
	}

	_, _ = h.Svc.generateOTP(&user, OTPPurposeEmailVerify)

	c.JSON(http.StatusCreated, gin.H{"message": "customer registered, check email for OTP"})
}

func (h *Handler) checkUnique(phone, email, username string) error {
	var count int64
	if err := h.DB.Model(&models.User{}).Where("phone = ?", phone).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("phone already in use")
	}
	if err := h.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("email already in use")
	}
	if err := h.DB.Model(&models.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("username already in use")
	}
	return nil
}

func (h *Handler) VerifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.Svc.VerifyOTP(req.Email, req.OTP, req.Purpose)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Purpose == OTPPurposeEmailVerify {
		user.IsEmailVerified = true
		_ = h.DB.Save(user).Error
	}

	token, err := middleware.GenerateToken(h.Cfg, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "otp verified",
		"data": gin.H{
			"user": gin.H{
				"id":         user.ID,
				"first_name": user.FirstName,
				"last_name":  user.LastName,
				"email":      user.Email,
				"phone":      user.Phone,
				"username":   user.Username,
				// "primary_role_key": user.PrimaryRoleKey,
			},
			"token": token,
		},
	})
}

func (h *Handler) Login(expectedRoleKey string) gin.HandlerFunc {
	return func(c *gin.Context) {

		var req LoginRequest
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user models.User

		// Load company + roles
		if err := h.DB.
			Preload("Company").
			Preload("UserRoles.Role").
			Where("email = ?", req.Email).
			First(&user).Error; err != nil {

			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		// Password check
		if !user.CheckPassword(req.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		// --------------------------
		// Extract all roles from DB
		// --------------------------
		var roles []string
		for _, ur := range user.UserRoles {
			roles = append(roles, ur.Role.Key)
		}

		// --------------------------
		// OPTIONAL: Check role allowed
		// --------------------------
		if expectedRoleKey != "" {
			allowed := false
			for _, r := range roles {
				if r == expectedRoleKey {
					allowed = true
					break
				}
			}
			if !allowed {
				c.JSON(http.StatusForbidden, gin.H{"error": "role not allowed"})
				return
			}
		}

		// --------------------------
		// Generate JWT Token with roles
		// --------------------------
		token, err := middleware.GenerateTokenWithRoles(h.Cfg, &user, roles)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		// --------------------------
		// Store token in DB
		// --------------------------
		ip := c.ClientIP()
		ua := c.GetHeader("User-Agent")

		err = h.Svc.SaveAuthToken(int64(user.ID), token, ip, ua)
		if err != nil {
			c.JSON(500, gin.H{"error": "failed to store token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "login successful",
			"data": gin.H{
				"user": gin.H{
					"id":         user.ID,
					"first_name": user.FirstName,
					"last_name":  user.LastName,
					"email":      user.Email,
					"phone":      user.Phone,
					"username":   user.Username,
					"company":    user.Company,
				},
				"user_roles": roles, // <- Added
				"token": token,
				"status": "success",
			},
		}) 
	}
}

func (h *Handler) ForgotPassword(c *gin.Context) {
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

func (h *Handler) ResetPassword(c *gin.Context) {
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

func (h *Handler) AdminLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "logged out, discard token on client"})
}

func (h *Handler) CustomerLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "logged out, discard token on client"})
}

func (h *Handler) Logout(c *gin.Context) {
	userID := c.MustGet("user_id").(int64)

	tokenStr := extractToken(c) // Bearer থেকে token নাও

	// Hard delete from DB
	err := h.Svc.Logout(userID, tokenStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to logout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "logged out successfully",
	})
}

func extractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}

	return parts[1]
}
