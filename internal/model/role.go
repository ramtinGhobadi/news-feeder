package model


type Role struct{
	BaseModel

	Title string `gorm:"size:100;uniqueIndex;not null"`

	Permissions []Permission `gorm:"many2many:role_permissions;"`
}