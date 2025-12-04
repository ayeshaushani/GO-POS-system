// dto/item_dto.go
package dto

type CreateItemDTO struct {
    Name        string  `json:"name" binding:"required"`
    Description string  `json:"description" binding:"required"`
    Price       float64 `json:"price" binding:"required"`
	 Qty         int     `json:"qty" binding:"required"`
}

type UpdateItemDTO struct {
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
}