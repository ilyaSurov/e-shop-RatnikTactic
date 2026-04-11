package model

type CartItem struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	UserID    uint `json:"user_id" gorm:"index"` // внешний ключ на User
	ProductID uint `json:"product_id" gorm:"index"`
	Quantity  uint `json:"quantity"` // количество одного товара
	// можно добавить поля: price_at_add, total и т.п. позже
}

// Cart = список CartItem для пользователя
// В базе это просто таблица cart_items с user_id + product_id + quantity
