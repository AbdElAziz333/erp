package user

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	FullName      string `gorm:"size:100;not null"`
	Email         string `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash  string `gorm:"size:255;not null" json:"-"`
	IsActive      bool   `gorm:"default:false"`
	EmailVerified bool   `gorm:"default:false"`
	Role          string `gorm:"size:100;not null"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

type RegistrationSession struct {
	otp string
}

func (p *User) BeforeCreate(tx *gorm.DB) (err error) {
	p.ID = uuid.New()
	return
}