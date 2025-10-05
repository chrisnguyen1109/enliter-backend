package models

import (
	"enliter-backend/internal/pkg/enum"
	"enliter-backend/internal/pkg/helpers"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	Base
	Email          string        `gorm:"type:varchar(255);not null;uniqueIndex"`
	PasswordHash   *string       `gorm:"type:varchar(255)"`
	FirstName      string        `gorm:"not null;type:varchar(255)"`
	LastName       string        `gorm:"not null;type:varchar(255)"`
	PhoneNumber    *string       `gorm:"type:varchar(50)"`
	Bio            *string       `gorm:"type:text"`
	ActivatedAt    *time.Time    `json:"activated_at"`
	DeactivatedAt  *time.Time    `json:"deactivated_at"`
	OrganizationID *uuid.UUID    `gorm:"type:uuid;index"`
	Organization   *Organization `gorm:"foreignKey:OrganizationID"`
	Workspaces     []Workspace   `gorm:"many2many:user_workspaces;constraint:OnDelete:CASCADE"`

	// Virtual
	Password string `grom:"-"`
}

func (u *User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

func (u *User) IsActive() bool {
	return u.ActivatedAt != nil && u.DeactivatedAt == nil
}

func (u *User) GetStatus() enum.UserStatus {
	if u.DeactivatedAt != nil {
		return enum.UserStatusDeactivated
	}

	if u.ActivatedAt != nil {
		return enum.UserStatusActive
	}

	return enum.UserStatusPending
}

func (u *User) BeforeSave(_ *gorm.DB) error {
	if u.Password == "" {
		return nil
	}

	hashed, err := helpers.HashPassword(u.Password)
	if err != nil {
		return err
	}

	u.PasswordHash = &hashed
	u.Password = ""

	return nil
}
