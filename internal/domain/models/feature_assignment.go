package models

import (
	"enliter-backend/internal/pkg/enum"

	"github.com/google/uuid"
)

type FeatureAssignment struct {
	Base
	Scope      enum.Scope `gorm:"type:varchar(50);not null;index;check:scope IN ('system', 'organization', 'workspace')"`
	AssignerID uuid.UUID  `gorm:"type:uuid;not null;index:idx_assigner_scope"`
	FeatureID  uuid.UUID  `gorm:"type:uuid;not null;index"`
	Feature    *Feature   `gorm:"foreignKey:FeatureID"`
}
