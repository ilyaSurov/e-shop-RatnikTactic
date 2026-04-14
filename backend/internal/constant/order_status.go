// internal/constant/order_status.go
package constant

import "backend/internal/model"

const (
	OrderStatusNew        = model.OrderStatusNew
	OrderStatusInProgress = model.OrderStatusInProgress
	OrderStatusPaid       = model.OrderStatusPaid
	OrderStatusDelivered  = model.OrderStatusDelivered
	OrderStatusCancelled  = model.OrderStatusCancelled
)
