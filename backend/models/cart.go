package models

import "time"

type CartItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	FlowerID  uint      `gorm:"index;not null" json:"flower_id"`
	Quantity  int       `gorm:"default:1" json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	// joined fields
	FlowerName  string  `gorm:"-" json:"flower_name,omitempty"`
	FlowerImage string  `gorm:"-" json:"flower_image,omitempty"`
	Price       float64 `gorm:"-" json:"price,omitempty"`
	Stock       int     `gorm:"-" json:"stock,omitempty"`
}

func (CartItem) TableName() string {
	return "cart_items"
}
