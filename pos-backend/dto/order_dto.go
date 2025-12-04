// dto/order_dto.go
package dto

type CreateOrderItemDTO struct {
	ItemID   uint `json:"itemId" binding:"required"`
	Quantity int  `json:"quantity" binding:"required"`
}

type CreateOrderDTO struct {
	CustomerID uint                 `json:"customerId" binding:"required"`
	Items      []CreateOrderItemDTO `json:"items" binding:"required"`
}