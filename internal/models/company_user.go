package models


type CompanyUser struct {
	Base
	CompanyID string `gorm:"size:100;not null" json:"company_id"`
	UserID  string `gorm:"size:100;not null" json:"user_id"`
	CustomerID     string `gorm:"size:255;not null" json:"customer_id"`
	Status     string `gorm:"size:20;not null" json:"status"`			
}