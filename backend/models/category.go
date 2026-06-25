package models

import "time"

type Category struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Name        string     `gorm:"size:50;not null" json:"name"`
	Description string     `gorm:"size:255;default:''" json:"description"`
	ParentID    *uint      `gorm:"index;default:null" json:"parent_id"`
	SortOrder   int        `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time  `json:"created_at"`
	// Joined
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

func (Category) TableName() string {
	return "categories"
}
