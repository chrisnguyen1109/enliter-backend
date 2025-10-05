package models

import (
	"time"

	"github.com/google/uuid"
)

type OrgPackageSubscription struct {
	Base
	OrganizationID uuid.UUID     `gorm:"type:uuid;not null;index:idx_org_subscription"`
	Organization   *Organization `gorm:"foreignKey:OrganizationID"`
	PackageID      uuid.UUID     `gorm:"type:uuid;not null;index:idx_pkg_subscription"`
	Package        *Package      `gorm:"foreignKey:PackageID"`
	Notes          *string       `gorm:"type:text"`
	PeriodStart    time.Time     `gorm:"not null;index:idx_subscription_period"`
	PeriodEnd      *time.Time    `gorm:"index:idx_subscription_period"`
}
