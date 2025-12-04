package models

type Customer struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"size:150" json:"name"`
	Email   string `gorm:"unique;size:255" json:"email"`
	Phone   string `gorm:"size:15" json:"phone"`
	Address string `json:"address"`
	Orders  []Order `json:"orders"`
}


// type Customer struct {
// 	ID      uint   `gorm:"primaryKey"`
// 	Name    string `gorm:"size:150"`
// 	Email   string `gorm:"unique;size:255"`
// 	Phone   string `gorm:"size:15"`
// 	Address string
// 	Orders  []Order
// }