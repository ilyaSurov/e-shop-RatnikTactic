// internal/model/order.go
package model

import "time"

type Order struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id" gorm:"index"`
	Status     string    `json:"status" gorm:"default:'new'"`
	TotalPrice float64   `json:"total_price"`
	Address    string    `json:"address"` // адрес доставки
	Comment    string    `json:"comment"` // комментарий к заказу
	Phone      string    `json:"phone"`   // контактный телефон
	Email      string    `json:"email"`   // контактная почта
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
