package model

import "gorm.io/gorm"

type ShortUrl struct {
	gorm.Model
	Key string
	Url string
}
