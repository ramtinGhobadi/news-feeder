package model

import "time"


type News struct {
	BaseModel

	Title       string `gorm:"size:255;not null"`
	Slug		string `gorm:"size:100;uniqueIndex"`
	Content     string `gorm:"type:text"`
	Summary     string `gorm:"type:text"`

	ImageURL    string `gorm:"type:text"`
	ViewCount 	uint64 `gorm:"default:0"`

	SourceName  string `gorm:"size:100"`
	SourceURL   string `gorm:"type:text;uniqueIndex"`

	PublishedAt time.Time

	IsActive    bool

	CategoryID  uint
	Category    Category

	Tags []Tag `gorm:"many2many:news_tags;"`
}