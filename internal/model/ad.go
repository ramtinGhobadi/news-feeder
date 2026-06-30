package model

import "time"

type Ad struct {
	BaseModel

	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`

	ImageURL    string `gorm:"type:text"`
	TargetURL   string `gorm:"type:text"`

	Position    string `gorm:"size:50"`
	Priority    uint

	StartAt     time.Time
	EndAt       time.Time

	ViewCount   uint64 `gorm:"default:0"`
	ClickCount  uint64 `gorm:"default:0"`

	IsActive    bool `gorm:"default:true"`
}