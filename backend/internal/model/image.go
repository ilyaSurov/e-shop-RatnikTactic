// internal/model/image.go
package model

type Image struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	ProductID uint   `json:"product_id" gorm:"index"`
	Src       string `json:"src"` // URL / путь к изображению
	Alt       string `json:"alt"` // описание для SEO
}
