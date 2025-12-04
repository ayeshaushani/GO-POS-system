// service/item_service_impl.go
package service

import (
    "pos-backend/models"
    "pos-backend/repository"
)

type itemServiceImpl struct {
    repo repository.ItemRepository
}

func NewItemService(repo repository.ItemRepository) ItemService {
    return &itemServiceImpl{repo: repo}
}

func (s *itemServiceImpl) CreateItem(item *models.Item) error {
    return s.repo.Create(item)
}

func (s *itemServiceImpl) GetAllItems() ([]models.Item, error) {
    return s.repo.FindAll()
}

func (s *itemServiceImpl) GetItemByID(id uint) (*models.Item, error) {
    return s.repo.FindByID(id)
}

func (s *itemServiceImpl) UpdateItem(item *models.Item) error {
    return s.repo.Update(item)
}

func (s *itemServiceImpl) DeleteItem(id uint) error {
    return s.repo.Delete(id)
}