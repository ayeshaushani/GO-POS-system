// service/order_service.go
package service

import (
	"pos-backend/dto"
	"pos-backend/models"
)

type OrderService interface {
	CreateOrder(orderDTO dto.CreateOrderDTO) (*models.Order, error)
	GetOrderByID(id uint) (*models.Order, error)
	GetAllOrders() ([]models.Order, error)
}