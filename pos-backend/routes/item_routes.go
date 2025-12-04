// routes/item_routes.go
package routes

import (
    "github.com/gin-gonic/gin"
    "pos-backend/config"
    "pos-backend/controllers"
    "pos-backend/repository"
    "pos-backend/service"
)

func RegisterItemRoutes(router *gin.Engine) {
    itemRepo := repository.NewItemRepository(config.DB)
    itemService := service.NewItemService(itemRepo)
    itemController := controllers.NewItemController(itemService)

    itemGroup := router.Group("/items")
    {
        itemGroup.POST("/", itemController.CreateItem)
        itemGroup.GET("/", itemController.GetAllItems)
        itemGroup.GET("/:id", itemController.GetItemByID)
        itemGroup.PUT("/:id", itemController.UpdateItem)
        itemGroup.DELETE("/:id", itemController.DeleteItem)
    }
}