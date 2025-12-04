// routes/order_routes.go
package routes

import (
	"github.com/gin-gonic/gin"
	"pos-backend/config"
	"pos-backend/controllers"
	"pos-backend/repository"
	"pos-backend/service"
)

func RegisterOrderRoutes(router *gin.Engine) {
	orderRepo := repository.NewOrderRepository(config.DB)
	itemRepo := repository.NewItemRepository(config.DB)
	orderService := service.NewOrderService(orderRepo, itemRepo, config.DB)
	orderController := controllers.NewOrderController(orderService)

	// orderGroup := router.Group("/orders")
	// {
	// 	orderGroup.POST("", orderController.CreateOrder)
	// 	orderGroup.GET("", orderController.GetAllOrders)
	// 	orderGroup.GET("/:id", orderController.GetOrderByID)
	// }
	orderGroup := router.Group("/orders")
{
    orderGroup.POST("", orderController.CreateOrder)     // ✅ GOOD
    orderGroup.GET("", orderController.GetAllOrders)     // ✅ GOOD
    orderGroup.GET("/:id", orderController.GetOrderByID)
}
}