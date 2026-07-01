package model

type Setting struct {
	BaseModel

	Key         string `gorm:"size:100;uniqueIndex;not null"`
	Value       string `gorm:"type:text"`
	Section	    string `gorm:"size:100"`   	
	Description string `gorm:"type:text"`
}