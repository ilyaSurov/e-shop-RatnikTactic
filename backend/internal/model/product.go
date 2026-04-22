// internal/model/product.go
package model

import "time"

// ProductCharacteristicItem — характеристика товара для JSON-ответов (не колонка БД).
type ProductCharacteristicItem struct {
	ID               uint   `json:"id"`
	CharacteristicID uint   `json:"characteristic_id"`
	Title            string `json:"title"`
	Value            string `json:"value"`
}

type Product struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Title           string    `json:"title" gorm:"not null"`
	Description     string    `json:"description"`
	Article         string    `json:"article" gorm:"unique;not null"`
	SKU             string    `json:"sku" gorm:"not null"`
	Price           float64   `json:"price" gorm:"not null"`
	CategoryID      uint      `json:"category_id" gorm:"index"`
	BrandID         uint      `json:"brand_id" gorm:"index"`
	SrcMainImg      string    `json:"src_main_img"`          // URL / путь к основной картинке
	Stock           uint      `json:"stock" gorm:"not null"` // количество на складе
	TimestampCreate time.Time `json:"created_at"`
	TimestampUpdate time.Time `json:"updated_at"`

	Characteristics []ProductCharacteristicItem `json:"characteristics,omitempty" gorm:"-"`
}
