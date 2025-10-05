package models

import (
	"enliter-backend/internal/pkg/enum"

	"gorm.io/datatypes"
)

type Function struct {
	Base
	Name       string         `gorm:"type:varchar(255);not null"`
	Scope      enum.Scope     `gorm:"type:varchar(50);not null;index;check:scope IN ('system', 'organization', 'workspace')"`
	Operation  string         `gorm:"type:varchar(255);not null"`
	Resource   string         `gorm:"type:varchar(255);not null"`
	Executor   string         `gorm:"type:regprocedure;not null"`
	Parameters datatypes.JSON `gorm:"type:jsonb;not null;default:'{}'"`
}
