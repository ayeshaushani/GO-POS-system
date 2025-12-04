// routes/customer_routes.go
package routes

import (
	"github.com/gin-gonic/gin"
	"pos-backend/config"
	"pos-backend/controllers"
	"pos-backend/repository"
	"pos-backend/service"
)

func RegisterCustomerRoutes(router *gin.Engine) {
    customerRepo := repository.NewCustomerRepository(config.DB)
    customerService := service.NewCustomerService(customerRepo)
    customerController := controllers.NewCustomerController(customerService)

    customerGroup := router.Group("/customers")
    {
        customerGroup.POST("", customerController.CreateCustomer)
        customerGroup.GET("", customerController.GetAllCustomers)
        customerGroup.GET("/:id", customerController.GetCustomerByID)
        customerGroup.PUT("/:id", customerController.UpdateCustomer)
        customerGroup.DELETE("/:id", customerController.DeleteCustomer)
    }
}