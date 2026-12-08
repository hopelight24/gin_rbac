package router

import (
	"deshiadvisor_backend/config"
	"deshiadvisor_backend/internal/admin"
	"deshiadvisor_backend/internal/auth"

	// "deshiadvisor_backend/internal/company"
	// "deshiadvisor_backend/internal/customer"
	"deshiadvisor_backend/internal/database"
	"deshiadvisor_backend/internal/middleware"
	"os"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, e *casbin.Enforcer, cfg config.Config) *gin.Engine {
	database.SeedBaseData(db)

	r := gin.Default()

	allowedDomain := os.Getenv("FRONTEND_URL")

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			allowedDomain,
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// inject db + enforcer into context
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Set("enforcer", e)
		c.Next()
	})

	api := r.Group("/api")
	v1 := api.Group("/v1")

	authHandler := auth.NewHandler(db, cfg)
	adminHandler := auth.NewAdminHandler(db, cfg)

	// common auth
	// authGroup := v1.Group("/auth")
	// {
	// 	authGroup.POST("/register/company", authHandler.RegisterCompany)
	// 	authGroup.POST("/register/customer", authHandler.RegisterCustomer)
	// 	authGroup.POST("/verify-otp", authHandler.VerifyOTP)
	// }

	// super admin
	adminGroup := v1.Group("/admin")
	{
		adminGroup.POST("/login", adminHandler.Login("superadmin"))
		adminGroup.POST("/forgot-password", adminHandler.ForgotPassword)
		adminGroup.POST("/reset-password", adminHandler.ResetPassword)

		protected := adminGroup.Group("")
		protected.Use(middleware.AuthMiddleware(db, cfg), middleware.RBACMiddleware(e))
		{
			protected.GET("/profile", admin.GetProfile)
			protected.PUT("/profile", admin.UpdateProfile)
			protected.GET("/logout", authHandler.AdminLogout)

			// rbacGroup := protected.Group("/rbac")
			// {
			// 	rbacGroup.POST("/roles", admin.CreateRole)
			// 	rbacGroup.GET("/roles", admin.ListRoles)
			// 	rbacGroup.POST("/permissions", admin.CreatePermission)
			// 	rbacGroup.GET("/permissions", admin.ListPermissions)
			// 	rbacGroup.POST("/roles/:id/permissions", admin.AssignPermissionsToRole)
			// 	rbacGroup.POST("/users/:id/roles", admin.AssignRolesToUser)
			// }
		}
	}

	// company
	// companyGroup := v1.Group("/company")
	// {
	// 	companyGroup.POST("/login", authHandler.Login("company_admin"))
	// 	companyGroup.POST("/forgot-password", authHandler.ForgotPassword)
	// 	companyGroup.POST("/reset-password", authHandler.ResetPassword)

	// 	protected := companyGroup.Group("")
	// 	protected.Use(middleware.AuthMiddleware(db, cfg), middleware.RBACMiddleware(e))
	// 	{
	// 		protected.GET("/profile", company.GetProfile)
	// 		protected.PUT("/profile", company.UpdateProfile)
	// 		protected.POST("/logout", authHandler.Logout)
	// 	}
	// }

	// customer
	// customerGroup := v1.Group("/customer")
	// {
	// 	customerGroup.POST("/login", authHandler.Login("customer"))
	// 	customerGroup.POST("/forgot-password", authHandler.ForgotPassword)
	// 	customerGroup.POST("/reset-password", authHandler.ResetPassword)

	// 	protected := customerGroup.Group("")
	// 	protected.Use(middleware.AuthMiddleware(db, cfg), middleware.RBACMiddleware(e))
	// 	{
	// 		protected.GET("/profile", customer.GetProfile)
	// 		protected.PUT("/profile", customer.UpdateProfile)
	// 		protected.GET("/logout", authHandler.CustomerLogout)
	// 	}
	// }

	return r
}
