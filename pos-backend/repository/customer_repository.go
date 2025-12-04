// repository/customer_repository.go
package repository

import "pos-backend/models"

type CustomerRepository interface {
	Create(customer *models.Customer) error
	FindAll() ([]models.Customer, error)
	FindByID(id uint) (*models.Customer, error)
	Update(customer *models.Customer) error
	Delete(id uint) error
}