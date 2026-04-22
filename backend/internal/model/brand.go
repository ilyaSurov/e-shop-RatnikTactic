package model

import "time"

// Brand — производитель / бренд товара (одно изображение).
type Brand struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Title           string    `json:"title" gorm:"not null"`
	SrcImg          string    `json:"src_img"`
	TimestampCreate time.Time `json:"created_at"`
	TimestampUpdate time.Time `json:"updated_at"`
}
