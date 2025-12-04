// controllers/item_controller.go
package controllers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "pos-backend/dto"
    "pos-backend/models"
    "pos-backend/service"
)

type ItemController struct {
    service service.ItemService
}

func NewItemController(s service.ItemService) *ItemController {
    return &ItemController{service: s}
}

func (ic *ItemController) CreateItem(c *gin.Context) {
    var dto dto.CreateItemDTO
    if err := c.ShouldBindJSON(&dto); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    item := models.Item{
    Name:        dto.Name,
    Description: dto.Description,
    Price:       dto.Price,
    Qty:         dto.Qty,
}
    if err := ic.service.CreateItem(&item); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create item"})
        return
    }
    c.JSON(http.StatusCreated, item)
}

func (ic *ItemController) GetAllItems(c *gin.Context) {
    items, err := ic.service.GetAllItems()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch items"})
        return
    }
    c.JSON(http.StatusOK, items)
}

func (ic *ItemController) GetItemByID(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
        return
    }
    item, err := ic.service.GetItemByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
        return
    }
    c.JSON(http.StatusOK, item)
}

func (ic *ItemController) UpdateItem(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
        return
    }
    var dto dto.UpdateItemDTO
    if err := c.ShouldBindJSON(&dto); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    item, err := ic.service.GetItemByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
        return
    }

    if dto.Name != "" {
        item.Name = dto.Name
    }
    if dto.Description != "" {
        item.Description = dto.Description
    }
    if dto.Price != 0 {
        item.Price = dto.Price
    }
    if err := ic.service.UpdateItem(item); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update item"})
        return
    }
    c.JSON(http.StatusOK, item)
}

func (ic *ItemController) DeleteItem(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
        return
    }
    if err := ic.service.DeleteItem(uint(id)); err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "Item deleted"})
}