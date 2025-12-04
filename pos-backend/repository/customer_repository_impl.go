// repository/customer_repository_impl.go
package repository

import (
	"gorm.io/gorm"
	"pos-backend/models"
)

type customerRepositoryImpl struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &customerRepositoryImpl{db: db}
}

func (r *customerRepositoryImpl) Create(customer *models.Customer) error {
	return r.db.Create(customer).Error
}

func (r *customerRepositoryImpl) FindAll() ([]models.Customer, error) {
	var customers []models.Customer
	err := r.db.Find(&customers).Error
	return customers, err
}

func (r *customerRepositoryImpl) FindByID(id uint) (*models.Customer, error) {
	var customer models.Customer
	err := r.db.First(&customer, id).Error
	return &customer, err
}

func (r *customerRepositoryImpl) Update(customer *models.Customer) error {
	return r.db.Save(customer).Error
}

func (r *customerRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&models.Customer{}, id).Error
}