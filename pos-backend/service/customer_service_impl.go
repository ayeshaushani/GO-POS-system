// service/customer_service_impl.go
package service

import (
	"pos-backend/models"
	"pos-backend/repository"
)

type customerServiceImpl struct {
	repo repository.CustomerRepository
}

func NewCustomerService(repo repository.CustomerRepository) CustomerService {
	return &customerServiceImpl{repo: repo}
}

func (s *customerServiceImpl) CreateCustomer(customer *models.Customer) error {
	return s.repo.Create(customer)
}
func (s *customerServiceImpl) GetAllCustomers() ([]models.Customer, error) {
	return s.repo.FindAll()
}
func (s *customerServiceImpl) GetCustomerByID(id uint) (*models.Customer, error) {
	return s.repo.FindByID(id)
}
func (s *customerServiceImpl) UpdateCustomer(customer *models.Customer) error {
	return s.repo.Update(customer)
}
func (s *customerServiceImpl) DeleteCustomer(id uint) error {
	return s.repo.Delete(id)
}