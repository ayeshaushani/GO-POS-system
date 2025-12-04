// repository/order_repository.go
package repository

import "pos-backend/models"

type OrderRepository interface {
	Create(tx any, order *models.Order) error
	FindByID(id uint) (*models.Order, error)
	FindAll() ([]models.Order, error)
}