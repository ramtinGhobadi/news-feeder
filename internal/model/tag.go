package model


type Tag struct{
	BaseModel

	Name string `gorm:"size:100;uniqueIndex"`
	Slug string	`gorm:"size:100;uniqueIndex"`

	News []News `gorm:"many2many:news_tags;"`
}