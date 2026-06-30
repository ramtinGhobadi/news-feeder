package model

type Setting struct {
	BaseModel

	Key         string `gorm:"size:100;uniqueIndex;not null"`
	Value       string `gorm:"type:text"`
	Description string `gorm:"type:text"`
}