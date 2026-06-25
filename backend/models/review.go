package models

import "time"

type Review struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	OrderID   uint      `gorm:"index;not null" json:"order_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	FlowerID  uint      `gorm:"index;not null" json:"flower_id"`
	Rating    uint8     `gorm:"not null" json:"rating"`
	Content   string    `gorm:"size:1000;default:''" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	// joined
	Username string `gorm:"-" json:"username,omitempty"`
}

func (Review) TableName() string {
	return "reviews"
}
