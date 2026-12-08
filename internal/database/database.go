package database

import (
	"log"

	"deshiadvisor_backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectPostgres(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func AutoMigrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(
			&models.Company{},
			&models.User{},
			&models.Admin{},
			&models.CompanyUser{},
			&models.Role{},
			&models.Permission{},
			&models.DefaultRolePermission{},
			&models.RolePermission{},
			&models.UserRole{},
			&models.OTP{},
			&models.AuthToken{},
		); err != nil {
			return err
		}
		return nil
	})
}

func SeedBaseData(db *gorm.DB) {
	// seed roles
	roles := []models.Role{
		{Key: models.RoleKeySuperAdmin, Name: "Super Admin", Description: "Global system administrator", Scope: "global"},
		{Key: models.RoleKeyCompanyAdmin, Name: "Company Admin", Description: "Company level administrator", Scope: "company"},
		{Key: models.RoleKeyCustomer, Name: "Customer", Description: "End user / customer", Scope: "global"},
	}

	for _, r := range roles {
		var existing models.Role
		if err := db.Where("key = ?", r.Key).First(&existing).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&r).Error; err != nil {
					log.Printf("failed to seed role %s: %v", r.Key, err)
				}
			}
		}
	}

	// seed super admin user if missing
	var count int64
	if err := db.Model(&models.Admin{}).Count(&count).Error; err != nil {
		log.Printf("seed superadmin count error: %v", err)
		return
	}
	if count == 0 {
		admin := models.Admin{
			FirstName: "Super",
			LastName:  "Admin",
			Email:     "superadmin@example.com",
			Phone:     "0000000000",
			Username:  "superadmin",
			// PrimaryRoleKey: models.RoleKeySuperAdmin,
			// IsEmailVerified: true,
		}
		if err := admin.SetPassword("123456"); err != nil {
			log.Printf("failed to set superadmin password: %v", err)
			return
		}
		if err := db.Create(&admin).Error; err != nil {
			log.Printf("failed to seed superadmin: %v", err)
			return
		}

		// attach role in user_roles
		// var role models.Role
		// if err := db.Where("key = ?", models.RoleKeySuperAdmin).First(&role).Error; err == nil {
		// 	ur := models.UserRole{UserID: user.ID, RoleID: role.ID}
		// 	if err := db.Create(&ur).Error; err != nil {
		// 		log.Printf("failed to link superadmin role: %v", err)
		// 	}
		// }
	}
}
