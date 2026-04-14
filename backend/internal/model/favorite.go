// internal/model/favorite.go
package model

type Favorite struct {
	UserID    uint `json:"user_id" gorm:"primaryKey;index"`
	ProductID uint `json:"product_id" gorm:"primaryKey;index"`
}
