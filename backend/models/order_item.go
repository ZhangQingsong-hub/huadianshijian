package models

import "time"

type OrderItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrderID     uint      `gorm:"index;not null" json:"order_id"`
	FlowerID    uint      `gorm:"index;not null" json:"flower_id"`
	FlowerName  string    `gorm:"size:100;not null" json:"flower_name"`
	FlowerImage string    `gorm:"size:500;default:''" json:"flower_image"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	Price       float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	CreatedAt   time.Time `json:"created_at"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
