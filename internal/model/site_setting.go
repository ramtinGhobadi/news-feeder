package model

type SiteSetting struct {
	BaseModel

	SiteName        string
	SiteDescription string `gorm:"type:text"`

	LogoURL         string `gorm:"type:text"`
	FaviconURL      string `gorm:"type:text"`

	MetaTitle       string
	MetaDescription string `gorm:"type:text"`
	MetaKeywords    string `gorm:"type:text"`

	DefaultLanguage string
	Timezone        string

	Email string
	Phone string

	Address string `gorm:"type:text"`

	FooterText string `gorm:"type:text"`
}