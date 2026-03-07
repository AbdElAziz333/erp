package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID            uint64 `gorm:"primaryKey"`
	FullName      string `gorm:"size:100;not null"`
	Email         string `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash  string `gorm:"size:255;not null" json:"-"`
	IsActive      bool   `gorm:"default:true"`
	EmailVerified bool   `gorm:"default:false"`
	Role          string `gorm:"size:100;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
