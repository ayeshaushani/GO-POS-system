// models/item.go
package models

type Item struct {
    ID          uint     `gorm:"primaryKey" json:"id"`
    Name        string   `gorm:"size:100" json:"name"`
    Description string   `gorm:"size:200" json:"description"`
    Price       float64  `json:"price"`
	Qty         int     `json:"qty"`   
    OrderItems  []OrderItem `json:"orderItems,omitempty"`
}