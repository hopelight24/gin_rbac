package models

 
type Company struct {
	Base
	Name  string `gorm:"size:255;not null" json:"name"`
	Phone string `gorm:"size:20;not null" json:"phone"`
	Email string `gorm:"size:255;not null" json:"email"`

	Users []User `json:"users,omitempty"`
}
