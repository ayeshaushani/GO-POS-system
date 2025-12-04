// repository/item_repository_impl.go
package repository

import (
    "gorm.io/gorm"
    "pos-backend/models"
)

type itemRepositoryImpl struct {
    db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
    return &itemRepositoryImpl{db: db}
}

func (r *itemRepositoryImpl) Create(item *models.Item) error {
    return r.db.Create(item).Error
}

func (r *itemRepositoryImpl) FindAll() ([]models.Item, error) {
    var items []models.Item
    err := r.db.Find(&items).Error
    return items, err
}

func (r *itemRepositoryImpl) FindByID(id uint) (*models.Item, error) {
    var item models.Item
    err := r.db.First(&item, id).Error
    return &item, err
}

func (r *itemRepositoryImpl) Update(item *models.Item) error {
    return r.db.Save(item).Error
}

func (r *itemRepositoryImpl) Delete(id uint) error {
    return r.db.Delete(&models.Item{}, id).Error
}