package model

import "time"

type User struct {
	BaseModel

	FirstName string
	LastName  string
	Mobile    string `gorm:"size:11;uniqueIndex;not null"`
	Address   string `gorm:"type:text"`
	Password  string `gorm:"size:255;not null"`

	RoleID uint
	Role   Role

	IsActive bool `gorm:"default:false"`

	LastLoginAt *time.Time
}
