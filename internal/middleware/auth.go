package middleware

import (
	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/models"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type CompanyClaims struct {
	UserID uint     `json:"user_id"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateCompanyToken(cfg config.Config, db *gorm.DB, user *models.User) (string, error) {
	// Load roles from DB
	roles, err := GetUserRoles(db, user.ID)
	if err != nil {
		return "", err
	}

	claims := CompanyClaims{
		UserID: user.ID,
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(cfg.JWTSecret))
}
func GenerateToken(cfg config.Config, user *models.User) (string, error) {
	claims := Claims{
		UserID: user.ID,
		Role:   "customer",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(cfg.JWTSecret))
}

func GenerateAdminToken(cfg config.Config, admin *models.Admin) (string, error) {
	claims := Claims{
		UserID: admin.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(cfg.JWTSecret))
}
func AuthMiddleware(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {

		// ------------------------
		// Extract Bearer token
		// ------------------------
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
			return
		}
		tokenStr := parts[1]

		// ------------------------
		// Parse into STRUCT claims (VERY IMPORTANT)
		// ------------------------
		tok, err := jwt.ParseWithClaims(tokenStr, &CompanyClaims{}, func(t *jwt.Token) (interface{}, error) {
			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		claims, ok := tok.Claims.(*CompanyClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		// ------------------------
		// Session validation (DB check)
		// ------------------------
		var at models.AuthToken
		err = db.
			Where("user_id = ? AND token = ?", claims.UserID, tokenStr).
			First(&at).Error

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired or logged out"})
			return
		}

		// ------------------------
		// Load full user (with roles)
		// ------------------------
		var user models.User
		if err := db.
			Preload("Company").
			Preload("UserRoles.Role").
			First(&user, claims.UserID).Error; err != nil {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		// ------------------------
		// Extract roles from JWT claims
		// ------------------------
		roles := claims.Roles // Already []string because Claims struct keeps it that way

		// ------------------------
		// Set to Gin context
		// ------------------------
		c.Set("user", &user)
		c.Set("roles", roles)

		c.Next()
	}
}

func GetUserRoles(db *gorm.DB, userID uint) ([]string, error) {
	var roles []string

	err := db.Table("user_roles as ur").
		Select("r.key").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ?", userID).
		Scan(&roles).Error

	return roles, err
}

func GenerateTokenWithRoles(cfg config.Config, user *models.User, roles []string) (string, error) {

	claims := CompanyClaims{
		UserID: user.ID,
		Roles:  roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return t.SignedString([]byte(cfg.JWTSecret))
}
