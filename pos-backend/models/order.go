// models/order.go
package models

import (
	"time"
)

type Order struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	CustomerID uint        `json:"customerId"`
	Customer   Customer    `json:"customer" gorm:"foreignKey:CustomerID"`
	Total      float64     `json:"total"`
	CreatedAt  time.Time   `json:"createdAt"`
	OrderItems []OrderItem `json:"orderItems" gorm:"foreignKey:OrderID"`
}