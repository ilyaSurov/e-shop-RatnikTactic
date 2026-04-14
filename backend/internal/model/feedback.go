// internal/model/feedback.go
package model

import "time"

type Feedback struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	FullName    string    `json:"full_name" gorm:"not null"`
	Email       string    `json:"email" gorm:"not null"`
	Phone       string    `json:"phone"`
	Message     string    `json:"message" gorm:"not null"`
	IsProcessed bool      `json:"is_processed" gorm:"default:false"`
	CreatedAt   time.Time `json:"created_at"`
}
