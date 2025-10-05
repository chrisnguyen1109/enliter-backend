package models

type Organization struct {
	Base
	Name          string                   `gorm:"type:varchar(255);not null"`
	Descriptions  *string                  `gorm:"type:text"`
	Users         []User                   `gorm:"foreignKey:OrganizationID"`
	Workspaces    []Workspace              `gorm:"foreignKey:OrganizationID"`
	Subscriptions []OrgPackageSubscription `gorm:"foreignKey:OrganizationID"`

	// Virtual
	CurrentSubscription *OrgPackageSubscription `gorm:"-"`
}
