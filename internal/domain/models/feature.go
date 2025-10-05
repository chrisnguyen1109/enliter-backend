package models

import "enliter-backend/internal/pkg/enum"

type Feature struct {
	Base
	Name         string     `gorm:"type:varchar(255);not null"`
	Scope        enum.Scope `gorm:"type:varchar(50);not null;index;check:scope IN ('system', 'organization', 'workspace')"`
	Descriptions *string    `gorm:"type:text"`
	Functions    []Function `gorm:"many2many:feature_functions;constraint:OnDelete:CASCADE"`
}
