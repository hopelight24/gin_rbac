package models

import (
	"golang.org/x/crypto/bcrypt"
	
)

const (
	RoleKeySuperAdmin  = "superadmin"
	RoleKeyCompanyAdmin = "company_admin"
	RoleKeyCustomer    = "customer"
)
type User struct {
	Base
	// CompanyID *uint    `json:"company_id"`
	// Company   *Company `json:"company,omitempty"`
	 CompanyID *uint     `gorm:"size:100;null" json:"company_id"`
	Company   Company  `gorm:"foreignKey:CompanyID;references:ID"`

	FirstName string `gorm:"size:100;not null" json:"first_name"`
	LastName  string `gorm:"size:100;not null" json:"last_name"`
	Email     string `gorm:"size:255;not null" json:"email"`
	Phone     string `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Username  string `gorm:"size:50;uniqueIndex;not null" json:"username"`

	PasswordHash    string `gorm:"not null" json:"-"`
	// PrimaryRoleKey  string `gorm:"size:50;index;not null" json:"primary_role"`

	IsEmailVerified bool `gorm:"default:false" json:"is_email_verified"`

	// UserRoles []UserRole `json:"roles,omitempty"`
	UserRoles []UserRole `gorm:"foreignKey:UserID" json:"roles,omitempty"`
	Roles []Role `gorm:"many2many:user_roles;joinForeignKey:UserID;joinReferences:RoleID"`
	CompanyUsers []CompanyUser `json:"company_users,omitempty"`
}

func (u *User) SetPassword(pw string) error {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(h)
	return nil
}

func (u *User) CheckPassword(pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pw)) == nil
}
