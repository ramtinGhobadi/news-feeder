package model

type Media struct {
	BaseModel

	FileName string
	FilePath string

	MimeType string

	Extension string

	Size int64

	Alt string
}
