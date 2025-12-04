// repository/item_repository.go
package repository

import "pos-backend/models"

type ItemRepository interface {
    Create(item *models.Item) error
    FindAll() ([]models.Item, error)
    FindByID(id uint) (*models.Item, error)
    Update(item *models.Item) error
    Delete(id uint) error
}