package models

import "time"

type Address struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"index;not null" json:"user_id"`
	RecipientName string    `gorm:"size:50;not null" json:"name"`
	Phone         string    `gorm:"size:20;not null" json:"phone"`
	Province      string    `gorm:"size:50;not null" json:"province"`
	City          string    `gorm:"size:50;not null" json:"city"`
	District      string    `gorm:"size:50;not null" json:"district"`
	Detail        string    `gorm:"size:255;not null" json:"detail"`
	IsDefault     bool      `gorm:"default:false" json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
}

func (Address) TableName() string {
	return "addresses"
}
