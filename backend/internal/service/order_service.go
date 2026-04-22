// internal/service/order_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
	"errors"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

// CreateOrderFromCart — создаёт заказ на основе товаров из корзины
func (s *OrderService) CreateOrderFromCart(ctx context.Context, userID uint, address, comment, phone, email string) (*model.Order, []model.OrderItem, error) {
	// 1. Получаем корзину пользователя
	cartItems, err := s.cartRepo.GetCartByUserID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	if len(cartItems) == 0 {
		return nil, nil, ErrCartEmpty
	}

	// 2. Создаём Order
	total := 0.0
	for _, item := range cartItems {
		product, err := s.productRepo.GetProductByID(ctx, item.ProductID)
		if err != nil {
			return nil, nil, err
		}
		price := product.Price
		total += price * float64(item.Quantity)
	}

	order := &model.Order{
		UserID:     userID,
		Status:     model.OrderStatusNew,
		TotalPrice: total,
		Address:    address,
		Comment:    comment,
		Phone:      phone,
		Email:      email,
	}

	if err := s.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, nil, err
	}

	// 3. Создаём OrderItems и списываем stock (заглушка stock, пока не реализован продукт)
	var orderItems []model.OrderItem
	for _, cartItem := range cartItems {
		product, err := s.productRepo.GetProductByID(ctx, cartItem.ProductID)
		if err != nil {
			return nil, nil, err
		}
		price := product.Price
		totalItemPrice := price * float64(cartItem.Quantity)

		item := model.OrderItem{
			OrderID:    order.ID,
			ProductID:  cartItem.ProductID,
			Title:      product.Title,
			Price:      price,
			Quantity:   cartItem.Quantity,
			TotalPrice: totalItemPrice,
		}

		if err := s.orderRepo.AddOrderItem(ctx, &item); err != nil {
			return nil, nil, err
		}

		orderItems = append(orderItems, item)
	}

	if err := s.cartRepo.ClearCart(ctx, userID); err != nil {
		return nil, nil, err
	}

	return order, orderItems, nil
}

// GetOrdersByUser возвращает список заказов пользователя
func (s *OrderService) GetOrdersByUser(ctx context.Context, userID uint) ([]model.Order, error) {
	return s.orderRepo.GetOrdersByUserID(ctx, userID)
}

// GetOrderDetails возвращает заказ + его OrderItems
func (s *OrderService) GetOrderDetails(ctx context.Context, orderID uint) (*model.Order, []model.OrderItem, error) {
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, nil, err
	}

	items, err := s.orderRepo.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, nil, err
	}

	return order, items, nil
}

var ErrCartEmpty = errors.New("cart is empty, cannot create order")

var ErrInvalidOrderStatus = errors.New("invalid order status")

func (s *OrderService) GetAllOrders(ctx context.Context) ([]model.Order, error) {
	return s.orderRepo.GetAllOrders(ctx)
}

func (s *OrderService) SetOrderStatus(ctx context.Context, orderID uint, status string) (*model.Order, error) {
	switch status {
	case model.OrderStatusNew, model.OrderStatusInProgress, model.OrderStatusPaid, model.OrderStatusDelivered, model.OrderStatusCancelled:
	default:
		return nil, ErrInvalidOrderStatus
	}

	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	order.Status = status
	if err := s.orderRepo.UpdateOrder(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}
