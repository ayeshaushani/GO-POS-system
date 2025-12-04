package models

type OrderItem struct {
    ID        uint    `gorm:"primaryKey" json:"id"`
    OrderID   uint    `json:"orderId"`
    ItemID    uint    `json:"itemId"`
    Item      Item    `json:"item" gorm:"foreignKey:ItemID"`
    Quantity  int     `gorm:"column:qty" json:"quantity"`
   UnitPrice float64 `gorm:"column:price" json:"unitPrice"`

}
