// internal/model/review.go
package model

import "time"

type Review struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id" gorm:"index"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Description string    `json:"description" gorm:"not null"`
	ProductID   *uint     `json:"product_id"`                       // необязательно привязка к товару
	IsApproved  bool      `json:"is_approved" gorm:"default:false"` // модерация
	CreatedAt   time.Time `json:"created_at"`
}
