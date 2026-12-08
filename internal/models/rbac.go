package models
 
type Role struct {
	Base

	Key         string  `gorm:"size:50;uniqueIndex;not null" json:"key"`
	Name        string  `gorm:"size:100;not null" json:"name"`
	Description string  `gorm:"size:255" json:"description"`
	Scope       string  `gorm:"size:20;default:'global'" json:"scope"`
	CompanyID   *uint   `json:"company_id"` // চাইলে *int64 রাখতে পারো, কিন্তু সব পাশে same টাইপ রাখো

	// Many-to-many with users via user_roles pivot table
	Users []User `gorm:"many2many:user_roles;" json:"users"`
}

// Permission represents a route + method / logical action.
type Permission struct {
	Base
	Key         string `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Name        string `gorm:"size:150;not null" json:"name"`
	Description string `gorm:"size:255" json:"description"`
	Path        string `gorm:"size:255;not null" json:"path"`
	Method      string `gorm:"size:20;not null" json:"method"`
}

type RolePermission struct {
	Base
	RoleID       uint       `json:"role_id"`
	Role         Role       `json:"role"`
	PermissionID uint       `json:"permission_id"`
	Permission   Permission `json:"permission"`
}

type DefaultRolePermission struct {
	Base
	RoleID       uint       `json:"role_id"`
	Role         Role       `json:"role"`
	PermissionID uint       `json:"permission_id"`
	Permission   Permission `json:"permission"`
}

type UserRole struct {
	Base

	UserID uint `gorm:"column:user_id;not null" json:"user_id"`
	RoleID uint `gorm:"column:role_id;not null" json:"role_id"`

	User User `gorm:"foreignKey:UserID" json:"user"`
	Role Role `gorm:"foreignKey:RoleID" json:"role"`
}
