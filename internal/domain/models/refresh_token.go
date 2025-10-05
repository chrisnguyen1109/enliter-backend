package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshToken struct {
	Base
	JTI       uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	User      *User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	SessionID uuid.UUID  `gorm:"type:uuid;not null;index"`
	ClientIP  string     `gorm:"not null;varchar(255)"`
	UserAgent string     `gorm:"not null;varchar(255)"`
	RevokedAt *time.Time `gorm:""`
	ExpiresAt time.Time  `gorm:"not null;index"`

	DeletedAt gorm.DeletedAt `gorm:"-"`
}
