package models

type Package struct {
	Base
	Name         string    `gorm:"type:varchar(255);not null"`
	Descriptions *string   `gorm:"type:text"`
	Features     []Feature `gorm:"many2many:package_features;constraint:OnDelete:CASCADE"`
}
