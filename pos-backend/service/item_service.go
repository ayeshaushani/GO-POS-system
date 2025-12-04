// service/item_service.go
package service

import "pos-backend/models"

type ItemService interface {
    CreateItem(item *models.Item) error
    GetAllItems() ([]models.Item, error)
    GetItemByID(id uint) (*models.Item, error)
    UpdateItem(item *models.Item) error
    DeleteItem(id uint) error
}