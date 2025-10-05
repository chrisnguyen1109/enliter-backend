package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserWorkspace struct {
	Base
	UserID      uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_user_workspace_unique"`
	User        *User      `gorm:"foreignKey:UserID"`
	WorkspaceID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_user_workspace_unique"`
	Workspace   *Workspace `gorm:"foreignKey:WorkspaceID"`

	DeletedAt gorm.DeletedAt `gorm:"-"`
}
