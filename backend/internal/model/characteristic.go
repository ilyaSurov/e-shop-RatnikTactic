// internal/model/characteristic.go
package model

type Characteristic struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Title string `json:"title" gorm:"not null"`
}
