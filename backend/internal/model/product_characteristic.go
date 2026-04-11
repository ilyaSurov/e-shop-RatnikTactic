// internal/model/product_characteristic.go
package model

type ProductCharacteristic struct {
	ID               uint   `json:"id" gorm:"primaryKey"`
	ProductID        uint   `json:"product_id" gorm:"index"`
	CharacteristicID uint   `json:"characteristic_id" gorm:"index"`
	Value            string `json:"value"` // например: "32 дюйма", "черный", "100 Вт"
}
