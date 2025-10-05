package models

import "github.com/google/uuid"

type Workspace struct {
	Base
	Name           string        `gorm:"type:varchar(255);not null"`
	Descriptions   *string       `gorm:"type:text"`
	OrganizationID uuid.UUID     `gorm:"type:uuid;not null;index"`
	Organization   *Organization `gorm:"foreignKey:OrganizationID"`
	Users          []User        `gorm:"many2many:user_workspaces;constraint:OnDelete:CASCADE"`
}
