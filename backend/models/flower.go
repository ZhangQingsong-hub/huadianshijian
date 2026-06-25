package models

import "time"

type Flower struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"size:100;not null" json:"name"`
	CategoryID    uint      `gorm:"index;not null" json:"category_id"`
	CategoryName  string    `gorm:"-" json:"category_name,omitempty"`
	MainImage     string    `gorm:"size:500;default:''" json:"main_image"`
	DetailImages  string    `gorm:"type:text" json:"detail_images"`
	Price         float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Meaning       string    `gorm:"size:500;default:''" json:"meaning"`
	Stock         int       `gorm:"default:0" json:"stock"`
	SalesCount    int       `gorm:"default:0" json:"sales_count"`
	Status        uint8     `gorm:"default:1" json:"status"`
	IsRecommended uint8     `gorm:"default:0" json:"is_recommended"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (Flower) TableName() string {
	return "flowers"
}
