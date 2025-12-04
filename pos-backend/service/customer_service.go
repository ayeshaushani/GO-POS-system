// service/customer_service.go
package service

import "pos-backend/models"

type CustomerService interface {
	CreateCustomer(c *models.Customer) error
	GetAllCustomers() ([]models.Customer, error)
	GetCustomerByID(id uint) (*models.Customer, error)
	UpdateCustomer(c *models.Customer) error
	DeleteCustomer(id uint) error
}