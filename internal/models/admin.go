package models

 import (
	"golang.org/x/crypto/bcrypt"
	
)
 
type Admin struct {
	Base 
	FirstName string `gorm:"size:100;not null" json:"first_name"`
	LastName  string `gorm:"size:100;not null" json:"last_name"`
	Email     string `gorm:"size:255;uniqueIndex;not null" json:"email"`
	Phone     string `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Username  string `gorm:"size:50;uniqueIndex;not null" json:"username"`
	PasswordHash    string `gorm:"not null" json:"-"` 
 
}
 

func (u *Admin) SetPassword(pw string) error {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(h)
	return nil
}

func (u *Admin) CheckPassword(pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pw)) == nil
}
