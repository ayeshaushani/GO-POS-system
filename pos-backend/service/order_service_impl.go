// service/order_service_impl.go
package service

import (
	"errors"
	"pos-backend/dto"
	"pos-backend/models"
	"pos-backend/repository"
	"gorm.io/gorm"
)

type orderServiceImpl struct {
	orderRepo repository.OrderRepository
	itemRepo  repository.ItemRepository
	db        *gorm.DB
}

func NewOrderService(orderRepo repository.OrderRepository, itemRepo repository.ItemRepository, db *gorm.DB) OrderService {
	return &orderServiceImpl{orderRepo: orderRepo, itemRepo: itemRepo, db: db}
}

func (s *orderServiceImpl) CreateOrder(orderDTO dto.CreateOrderDTO) (*models.Order, error) {
	var order *models.Order
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		var total float64
		var orderItems []models.OrderItem

		for _, dtoItem := range orderDTO.Items {
			item, err := s.itemRepo.FindByID(dtoItem.ItemID)
			if err != nil {
				return errors.New("item not found")
			}
			if dtoItem.Quantity <= 0 {
				return errors.New("quantity must be positive")
			}
			// If you want to support live stock reduction:
			// if item.Qty < dtoItem.Quantity {
			//     return errors.New("not enough quantity in stock")
			// }
			// item.Qty -= dtoItem.Quantity
			// if err := tx.Save(item).Error; err != nil {
			//     return err
			// }
			orderItems = append(orderItems, models.OrderItem{
				ItemID:    item.ID,
				Quantity:  dtoItem.Quantity,
				UnitPrice: item.Price,
			})
			total += item.Price * float64(dtoItem.Quantity)
		}

		order = &models.Order{
			CustomerID: orderDTO.CustomerID,
			Total:      total,
			OrderItems: orderItems,
		}
		if err := s.orderRepo.Create(tx, order); err != nil {
			return err
		}
		return nil
	})

	if txErr != nil {
		return nil, txErr
	}
	// Return order with preloads if needed:
	return s.orderRepo.FindByID(order.ID)
}

func (s *orderServiceImpl) GetOrderByID(id uint) (*models.Order, error) {
	return s.orderRepo.FindByID(id)
}

func (s *orderServiceImpl) GetAllOrders() ([]models.Order, error) {
	return s.orderRepo.FindAll()
}