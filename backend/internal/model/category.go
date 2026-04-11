// internal/model/category.go
package model

import "time"

type Category struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Title           string    `json:"title" gorm:"not null"`
	Slug            string    `json:"slug" gorm:"unique;not null"` // транслит для URL
	SrcImg          string    `json:"src_img"`                     // картинка категории
	MainCategoryID  *uint     `json:"main_category_id"`            // nullable, ссылка на “родитель”
	TimestampCreate time.Time `json:"created_at"`
	TimestampUpdate time.Time `json:"updated_at"`
}
