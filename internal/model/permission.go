package model


type Permission struct{
	BaseModel

	Name string `gorm:"size:100;uniqueIndex;not null"`
	Title string `gorm:"size:255;not null"`

	Role []Role `gorm:"many2many:role_permission"`
}