package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID uint64 `gorm:"primaryKey"`

	FirstName string `gorm:"size:100;not null"`
	LastName string `gorm:"size:100;not null"`
	Email string `gorm:"size:255;uniqueIndex;not null"`
	PhoneNumber string `gorm:"size:20"`
	
	Password string `gorm:"size:255;not null" json:"-"`

	Role string `gorm:"size:50;default:user"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}