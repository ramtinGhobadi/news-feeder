package model


type Category struct{
	BaseModel
	Name string 
	IsActive bool
	News []News	
}