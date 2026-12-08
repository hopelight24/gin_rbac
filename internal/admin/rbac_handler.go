package admin

import (
	"net/http"

	"deshiadvisor_backend/internal/models"
	"deshiadvisor_backend/internal/rbac"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateRoleRequest struct {
	Key         string `json:"key" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Scope       string `json:"scope" binding:"required"` // global/company
}

type CreatePermissionRequest struct {
	Key         string `json:"key" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Path        string `json:"path" binding:"required"`
	Method      string `json:"method" binding:"required"`
}

type AssignPermissionsRequest struct {
	PermissionIDs []uint `json:"permission_ids" binding:"required"`
}

// POST /api/v1/admin/rbac/roles
func CreateRole(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role := models.Role{
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		Scope:       req.Scope,
	}
	if err := db.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create role"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": role})
}

// GET /api/v1/admin/rbac/roles
func ListRoles(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var roles []models.Role
	if err := db.Find(&roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list roles"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": roles})
}

// POST /api/v1/admin/rbac/permissions
func CreatePermission(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	perm := models.Permission{
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		Path:        req.Path,
		Method:      req.Method,
	}
	if err := db.Create(&perm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create permission"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": perm})
}

// GET /api/v1/admin/rbac/permissions
func ListPermissions(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var perms []models.Permission
	if err := db.Find(&perms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list permissions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": perms})
}

// POST /api/v1/admin/rbac/roles/:id/permissions
func AssignPermissionsToRole(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	enforcer := c.MustGet("enforcer").(*casbin.Enforcer)

	var role models.Role
	if err := db.First(&role, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "role not found"})
		return
	}

	var req AssignPermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// delete existing role_permissions
	if err := db.Where("role_id = ?", role.ID).Delete(&models.RolePermission{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear role permissions"})
		return
	}

	// recreate
	for _, pid := range req.PermissionIDs {
		rp := models.RolePermission{RoleID: role.ID, PermissionID: pid}
		if err := db.Create(&rp).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign permissions"})
			return
		}
	}

	// resync casbin policies
	if err := rbac.SyncFromDB(db, enforcer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync rbac"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "permissions assigned"})
}

// POST /api/v1/admin/rbac/users/:id/roles
type AssignRolesRequest struct {
	RoleIDs []uint `json:"role_ids" binding:"required"`
}

func AssignRolesToUser(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var user models.User
	if err := db.First(&user, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	var req AssignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.Where("user_id = ?", user.ID).Delete(&models.UserRole{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear user roles"})
		return
	}
	for _, rid := range req.RoleIDs {
		ur := models.UserRole{UserID: user.ID, RoleID: rid}
		if err := db.Create(&ur).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign roles"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "roles assigned"})
}
