package models

import(
	"gorm.io/gorm"
)

type URL struct{
	gorm.Model
	
	OriginalUrl string `gorm:"not null"`
	ShortCode string `gorm:"unique index"`
	CustomCode string

}


