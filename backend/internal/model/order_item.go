// internal/model/order_item.go
package model

type OrderItem struct {
	ID         uint    `json:"id" gorm:"primaryKey"`
	OrderID    uint    `json:"order_id" gorm:"index"`
	ProductID  uint    `json:"product_id"`
	Title      string  `json:"title"`       // название товара (можно копировать из Product при создании)
	Price      float64 `json:"price"`       // цена на момент заказа
	Quantity   uint    `json:"quantity"`    // количество
	TotalPrice float64 `json:"total_price"` // Price * Quantity
}
