// repository/order_repository_impl.go
package repository

import (
	"gorm.io/gorm"
	"pos-backend/models"
)

type orderRepositoryImpl struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepositoryImpl{db: db}
}

func (r *orderRepositoryImpl) Create(tx any, order *models.Order) error {
	// tx can be *gorm.DB or r.db
	switch db := tx.(type) {
	case *gorm.DB:
		return db.Create(order).Error
	default:
		return r.db.Create(order).Error
	}
}

func (r *orderRepositoryImpl) FindByID(id uint) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("OrderItems.Item").Preload("Customer").First(&order, id).Error
	return &order, err
}

func (r *orderRepositoryImpl) FindAll() ([]models.Order, error) {
	var orders []models.Order
	err := r.db.Preload("OrderItems.Item").Preload("Customer").Find(&orders).Error
	return orders, err
}